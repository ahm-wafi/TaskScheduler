// Integration tests for workspaces, members and invitations.
//
// They run the real router in memory (no server needed) against the PostgreSQL
// database from configs/dev.env. Each run signs up its own throwaway users
// (wstest-...@example.com) and deletes everything it created at the end.
//
// Run from the backend folder:
//
//	go test ./tests/ -v                       # all tests, with every step listed
//	go test ./tests/ -run Workspace/invite -v # only steps whose name matches
//
// Set TEST_DB_NAME to run against another database instead of the dev one.
package tests

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"backend/api/server/router"
	config "backend/configs"
	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/middleware"
	"backend/internal/app/rest_api/models"

	"github.com/gin-gonic/gin"
)

var app *gin.Engine

func TestMain(m *testing.M) {
	cfg, err := config.LoadConfig("../configs/dev.env")
	if err != nil {
		log.Fatalf("load config: %v", err)
	}
	if name := os.Getenv("TEST_DB_NAME"); name != "" {
		cfg.Database.DBName = name
	}
	if cfg.JWT.Secret == "" {
		log.Fatal("JWT_SECRET is not set in configs/dev.env")
	}
	middleware.SetJWTSecret(cfg.JWT.Secret)
	// Never send real emails from tests: sendEmail fails fast without a key,
	// and the handlers treat a failed email as non-fatal.
	os.Setenv("RESEND_API_KEY", "")

	gin.SetMode(gin.TestMode)
	log.SetOutput(io.Discard) // keep the GORM/handler logs out of the test output
	if err := database.Connect(cfg.Database.Host, cfg.Database.Port, cfg.Database.User,
		cfg.Database.Password, cfg.Database.DBName); err != nil {
		fmt.Fprintf(os.Stderr, "cannot connect to database %q: %v\n", cfg.Database.DBName, err)
		os.Exit(1)
	}
	log.SetOutput(os.Stderr)

	app = gin.New()
	router.Routes(app)

	code := m.Run()
	database.Close()
	os.Exit(code)
}

// ---------- helpers ----------

type user struct {
	ID, Email, Token string
	DefaultWS        string
}

type resp struct {
	Code int
	Body map[string]any
	Raw  string
}

// call sends a request through the router. token and workspace may be empty.
func call(t *testing.T, method, path, token, workspace string, body any) resp {
	t.Helper()
	var r io.Reader
	if body != nil {
		b, _ := json.Marshal(body)
		r = bytes.NewReader(b)
	}
	req := httptest.NewRequest(method, path, r)
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if workspace != "" {
		req.Header.Set("X-Workspace-ID", workspace)
	}
	w := httptest.NewRecorder()
	app.ServeHTTP(w, req)

	out := resp{Code: w.Code, Raw: w.Body.String()}
	_ = json.Unmarshal(w.Body.Bytes(), &out.Body)
	return out
}

func expect(t *testing.T, r resp, want int) {
	t.Helper()
	if r.Code != want {
		t.Fatalf("status = %d, want %d; body: %s", r.Code, want, r.Raw)
	}
}

func str(m map[string]any, key string) string {
	s, _ := m[key].(string)
	return s
}

func list(m map[string]any, key string) []map[string]any {
	raw, _ := m[key].([]any)
	out := make([]map[string]any, 0, len(raw))
	for _, v := range raw {
		if item, ok := v.(map[string]any); ok {
			out = append(out, item)
		}
	}
	return out
}

// findBy returns the first item whose key equals value, or nil.
func findBy(items []map[string]any, key, value string) map[string]any {
	for _, it := range items {
		if str(it, key) == value {
			return it
		}
	}
	return nil
}

// newUser signs up, verifies (using the token from the database) and logs in.
func newUser(t *testing.T, label string) user {
	t.Helper()
	email := fmt.Sprintf("wstest-%d-%s@example.com", time.Now().UnixNano(), label)
	const password = "Secret123!"

	r := call(t, "POST", "/users/signup", "", "", map[string]string{
		"first_name": "Test", "last_name": label, "email": email, "password": password,
	})
	expect(t, r, http.StatusCreated)
	id := str(r.Body, "user_id")
	t.Cleanup(func() { deleteUser(id) })

	var u models.User
	if err := database.DB.First(&u, "id = ?", id).Error; err != nil {
		t.Fatalf("load new user: %v", err)
	}
	r = call(t, "GET", "/users/verify?token="+u.EmailVerificationToken, "", "", nil)
	if r.Code != http.StatusSeeOther && r.Code != http.StatusOK {
		t.Fatalf("verify %s: status %d; body: %s", label, r.Code, r.Raw)
	}

	r = call(t, "POST", "/users/login", "", "", map[string]string{"email": email, "password": password})
	expect(t, r, http.StatusOK)

	ws := call(t, "GET", "/workspaces", str(r.Body, "token"), "", nil)
	expect(t, ws, http.StatusOK)
	def := ""
	if items := list(ws.Body, "workspaces"); len(items) > 0 {
		def = str(items[0], "id")
	}
	return user{ID: id, Email: email, Token: str(r.Body, "token"), DefaultWS: def}
}

// deleteUser removes a test user and everything tied to them.
func deleteUser(id string) {
	if id == "" {
		return
	}
	db := database.DB
	owned := db.Model(&models.Workspace{}).Select("id").Where("owner_id = ?", id)
	db.Where("workspace_id IN (?)", owned).Delete(&models.Event{})
	db.Where("workspace_id IN (?) OR invited_by_id = ?", owned, id).Delete(&models.WorkspaceInvitation{})
	db.Exec("DELETE FROM workspace_members WHERE user_id = ? OR workspace_id IN (?)", id, owned)
	db.Where("owner_id = ?", id).Delete(&models.Workspace{})
	var u models.User
	if db.First(&u, "id = ?", id).Error == nil {
		db.Where("email = ?", strings.ToLower(u.Email)).Delete(&models.WorkspaceInvitation{})
	}
	db.Delete(&models.User{}, "id = ?", id)
}

func isMember(workspaceID, userID string) bool {
	var n int64
	database.DB.Table("workspace_members").Where("workspace_id = ? AND user_id = ?", workspaceID, userID).Count(&n)
	return n > 0
}

// invite sends an invitation and returns its id as the invitee sees it.
func invite(t *testing.T, owner, invitee user, ws string) string {
	t.Helper()
	r := call(t, "POST", "/workspaces/"+ws+"/invitations", owner.Token, "", map[string]string{"email": invitee.Email})
	expect(t, r, http.StatusCreated)
	return str(r.Body, "id")
}

// atOnce runs fn n times in parallel and returns the results.
func atOnce(n int, fn func() int) []int {
	out := make([]int, n)
	start := make(chan struct{})
	var wg sync.WaitGroup
	for i := range out {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			out[i] = fn()
		}()
	}
	close(start)
	wg.Wait()
	return out
}

// ---------- tests ----------

func TestVerifyEmailAtOnceCreatesOneWorkspace(t *testing.T) {
	email := fmt.Sprintf("wstest-%d-verify@example.com", time.Now().UnixNano())
	r := call(t, "POST", "/users/signup", "", "", map[string]string{
		"first_name": "Test", "last_name": "verify", "email": email, "password": "Secret123!",
	})
	expect(t, r, http.StatusCreated)
	id := str(r.Body, "user_id")
	t.Cleanup(func() { deleteUser(id) })

	var u models.User
	if err := database.DB.First(&u, "id = ?", id).Error; err != nil {
		t.Fatal(err)
	}
	codes := atOnce(8, func() int {
		return call(t, "GET", "/users/verify?token="+u.EmailVerificationToken, "", "", nil).Code
	})

	var n int64
	database.DB.Model(&models.Workspace{}).Where("owner_id = ?", id).Count(&n)
	if n != 1 || !slices.Contains(codes, http.StatusSeeOther) {
		t.Fatalf("want 1 default workspace and one redirect, got %d workspaces, statuses %v", n, codes)
	}
}

func TestWorkspace(t *testing.T) {
	owner := newUser(t, "owner")
	member := newUser(t, "member")
	outsider := newUser(t, "outsider")
	var ws string // the workspace the steps below work on

	// --- workspaces ---

	t.Run("verify creates a default workspace", func(t *testing.T) {
		r := call(t, "GET", "/workspaces", owner.Token, "", nil)
		expect(t, r, http.StatusOK)
		items := list(r.Body, "workspaces")
		if len(items) != 1 || str(items[0], "name") != "Default Workspace" || items[0]["is_owner"] != true {
			t.Fatalf("want one owned 'Default Workspace', got %s", r.Raw)
		}
	})

	t.Run("create workspace", func(t *testing.T) {
		r := call(t, "POST", "/workspaces", owner.Token, "", map[string]string{"name": "  Team Alpha  "})
		expect(t, r, http.StatusCreated)
		ws = str(r.Body, "id")
		if str(r.Body, "name") != "Team Alpha" || r.Body["is_owner"] != true {
			t.Fatalf("want trimmed name and is_owner=true, got %s", r.Raw)
		}
		if !isMember(ws, owner.ID) {
			t.Fatal("owner was not added to workspace_members")
		}
	})

	t.Run("create workspace needs a name", func(t *testing.T) {
		expect(t, call(t, "POST", "/workspaces", owner.Token, "", map[string]string{}), http.StatusBadRequest)
	})

	t.Run("blank names are rejected", func(t *testing.T) {
		expect(t, call(t, "POST", "/workspaces", owner.Token, "", map[string]string{"name": "   "}), http.StatusBadRequest)
		expect(t, call(t, "PUT", "/workspaces/"+ws, owner.Token, "", map[string]string{"name": "   "}), http.StatusBadRequest)
	})

	t.Run("create workspace needs login", func(t *testing.T) {
		expect(t, call(t, "POST", "/workspaces", "", "", map[string]string{"name": "x"}), http.StatusUnauthorized)
	})

	t.Run("list workspaces paginates", func(t *testing.T) {
		r := call(t, "GET", "/workspaces?page=1&limit=1", owner.Token, "", nil)
		expect(t, r, http.StatusOK)
		page, _ := r.Body["pagination"].(map[string]any)
		if len(list(r.Body, "workspaces")) != 1 || page["total"] != float64(2) {
			t.Fatalf("want 1 item of total 2, got %s", r.Raw)
		}
	})

	t.Run("owner renames workspace", func(t *testing.T) {
		r := call(t, "PUT", "/workspaces/"+ws, owner.Token, "", map[string]string{"name": "Team Beta"})
		expect(t, r, http.StatusOK)
		if str(r.Body, "name") != "Team Beta" {
			t.Fatalf("name not updated: %s", r.Raw)
		}
	})

	t.Run("outsider cannot rename, delete or see members", func(t *testing.T) {
		expect(t, call(t, "PUT", "/workspaces/"+ws, outsider.Token, "", map[string]string{"name": "hijack"}), http.StatusNotFound)
		expect(t, call(t, "DELETE", "/workspaces/"+ws, outsider.Token, "", nil), http.StatusNotFound)
		expect(t, call(t, "GET", "/workspaces/"+ws+"/members", outsider.Token, "", nil), http.StatusForbidden)
	})

	t.Run("outsider does not see the workspace in their list", func(t *testing.T) {
		r := call(t, "GET", "/workspaces", outsider.Token, "", nil)
		if findBy(list(r.Body, "workspaces"), "id", ws) != nil {
			t.Fatalf("outsider can see workspace: %s", r.Raw)
		}
	})

	// --- invitations ---

	t.Run("only the owner can invite", func(t *testing.T) {
		expect(t, call(t, "POST", "/workspaces/"+ws+"/invitations", outsider.Token, "",
			map[string]string{"email": member.Email}), http.StatusNotFound)
	})

	t.Run("invite rejects bad email and the owner themself", func(t *testing.T) {
		expect(t, call(t, "POST", "/workspaces/"+ws+"/invitations", owner.Token, "",
			map[string]string{"email": "not-an-email"}), http.StatusBadRequest)
		expect(t, call(t, "POST", "/workspaces/"+ws+"/invitations", owner.Token, "",
			map[string]string{"email": owner.Email}), http.StatusBadRequest)
	})

	t.Run("inviting twice reuses the pending invitation", func(t *testing.T) {
		first := invite(t, owner, member, ws)
		second := invite(t, owner, member, ws)
		if first == "" || first != second {
			t.Fatalf("want the same invitation id, got %q and %q", first, second)
		}
		r := call(t, "GET", "/workspaces/"+ws+"/invitations", owner.Token, "", nil)
		expect(t, r, http.StatusOK)
		if n := len(list(r.Body, "invitations")); n != 1 {
			t.Fatalf("want 1 pending invitation, got %d: %s", n, r.Raw)
		}
	})

	t.Run("simultaneous invites create one invitation", func(t *testing.T) {
		codes := atOnce(8, func() int {
			return call(t, "POST", "/workspaces/"+ws+"/invitations", owner.Token, "", map[string]string{"email": member.Email}).Code
		})
		for _, code := range codes {
			if code != http.StatusCreated {
				t.Fatalf("want every invite to succeed, got %v", codes)
			}
		}
		r := call(t, "GET", "/workspaces/"+ws+"/invitations", owner.Token, "", nil)
		if n := len(list(r.Body, "invitations")); n != 1 {
			t.Fatalf("want 1 pending invitation, got %d: %s", n, r.Raw)
		}
	})

	t.Run("invite reports that the email was not sent", func(t *testing.T) {
		r := call(t, "POST", "/workspaces/"+ws+"/invitations", owner.Token, "", map[string]string{"email": member.Email})
		expect(t, r, http.StatusCreated)
		if r.Body["email_sent"] != false { // RESEND_API_KEY is empty in tests
			t.Fatalf("want email_sent=false, got %s", r.Raw)
		}
	})

	t.Run("invitee sees the invitation with workspace name", func(t *testing.T) {
		r := call(t, "GET", "/invitations", member.Token, "", nil)
		expect(t, r, http.StatusOK)
		inv := findBy(list(r.Body, "invitations"), "workspace_id", ws)
		if inv == nil {
			t.Fatalf("invitation missing: %s", r.Raw)
		}
		if w, _ := inv["workspace"].(map[string]any); str(w, "name") != "Team Beta" {
			t.Fatalf("workspace name missing on invitation: %s", r.Raw)
		}
	})

	t.Run("only the owner lists invitations", func(t *testing.T) {
		expect(t, call(t, "GET", "/workspaces/"+ws+"/invitations", member.Token, "", nil), http.StatusNotFound)
	})

	t.Run("someone else cannot accept the invitation", func(t *testing.T) {
		id := invite(t, owner, member, ws)
		expect(t, call(t, "POST", "/invitations/"+id+"/accept", outsider.Token, "", nil), http.StatusNotFound)
		if isMember(ws, outsider.ID) {
			t.Fatal("outsider joined through someone else's invitation")
		}
	})

	t.Run("owner cancels the invitation", func(t *testing.T) {
		id := invite(t, owner, member, ws)
		expect(t, call(t, "DELETE", "/workspaces/"+ws+"/invitations/"+id, owner.Token, "", nil), http.StatusOK)
		expect(t, call(t, "DELETE", "/workspaces/"+ws+"/invitations/"+id, owner.Token, "", nil), http.StatusNotFound)
		expect(t, call(t, "POST", "/invitations/"+id+"/accept", member.Token, "", nil), http.StatusNotFound)
		r := call(t, "GET", "/invitations", member.Token, "", nil)
		if findBy(list(r.Body, "invitations"), "id", id) != nil {
			t.Fatalf("cancelled invitation still listed: %s", r.Raw)
		}
	})

	t.Run("invitee declines", func(t *testing.T) {
		id := invite(t, owner, member, ws)
		r := call(t, "POST", "/invitations/"+id+"/decline", member.Token, "", nil)
		expect(t, r, http.StatusOK)
		if str(r.Body, "status") != "declined" || isMember(ws, member.ID) {
			t.Fatalf("want declined and not a member, got %s", r.Raw)
		}
		expect(t, call(t, "POST", "/invitations/"+id+"/accept", member.Token, "", nil), http.StatusNotFound)
	})

	t.Run("expired invitation cannot be accepted", func(t *testing.T) {
		id := invite(t, owner, member, ws)
		database.DB.Model(&models.WorkspaceInvitation{}).Where("id = ?", id).Update("expires_at", time.Now().Add(-time.Hour))
		expect(t, call(t, "POST", "/invitations/"+id+"/accept", member.Token, "", nil), http.StatusGone)
		database.DB.Delete(&models.WorkspaceInvitation{}, "id = ?", id)
	})

	t.Run("invitee accepts and becomes a member", func(t *testing.T) {
		id := invite(t, owner, member, ws)
		r := call(t, "POST", "/invitations/"+id+"/accept", member.Token, "", nil)
		expect(t, r, http.StatusOK)
		if str(r.Body, "status") != "accepted" || str(r.Body, "workspace_id") != ws {
			t.Fatalf("unexpected accept reply: %s", r.Raw)
		}
		r = call(t, "GET", "/workspaces", member.Token, "", nil)
		if w := findBy(list(r.Body, "workspaces"), "id", ws); w == nil || w["is_owner"] != false {
			t.Fatalf("member should see workspace with is_owner=false: %s", r.Raw)
		}
	})

	t.Run("inviting an existing member is rejected", func(t *testing.T) {
		expect(t, call(t, "POST", "/workspaces/"+ws+"/invitations", owner.Token, "",
			map[string]string{"email": member.Email}), http.StatusConflict)
	})

	// --- members ---

	t.Run("members list shows roles", func(t *testing.T) {
		r := call(t, "GET", "/workspaces/"+ws+"/members", member.Token, "", nil)
		expect(t, r, http.StatusOK)
		members := list(r.Body, "members")
		o, m := findBy(members, "id", owner.ID), findBy(members, "id", member.ID)
		if len(members) != 2 || o == nil || m == nil || str(o, "role") != "owner" || str(m, "role") != "member" {
			t.Fatalf("want owner+member, got %s", r.Raw)
		}
	})

	t.Run("member can use the workspace's events", func(t *testing.T) {
		r := call(t, "POST", "/events", member.Token, ws, map[string]any{"title": "shared task", "event_type": "task"})
		expect(t, r, http.StatusCreated)
		expect(t, call(t, "GET", "/events?event_type=task", owner.Token, ws, nil), http.StatusOK)
		expect(t, call(t, "GET", "/events?event_type=task", outsider.Token, ws, nil), http.StatusForbidden)
	})

	t.Run("member cannot manage the workspace", func(t *testing.T) {
		expect(t, call(t, "PUT", "/workspaces/"+ws, member.Token, "", map[string]string{"name": "x"}), http.StatusNotFound)
		expect(t, call(t, "DELETE", "/workspaces/"+ws, member.Token, "", nil), http.StatusNotFound)
		expect(t, call(t, "DELETE", "/workspaces/"+ws+"/members/"+owner.ID, member.Token, "", nil), http.StatusNotFound)
	})

	t.Run("owner cannot remove themself or leave", func(t *testing.T) {
		expect(t, call(t, "DELETE", "/workspaces/"+ws+"/members/"+owner.ID, owner.Token, "", nil), http.StatusBadRequest)
		expect(t, call(t, "POST", "/workspaces/"+ws+"/leave", owner.Token, "", nil), http.StatusBadRequest)
	})

	t.Run("owner removes a member", func(t *testing.T) {
		// An invitation left open for someone who is already a member must not let them back in
		leftover := models.WorkspaceInvitation{WorkspaceID: ws, Email: member.Email, InvitedByID: owner.ID,
			Status: models.InvitationStatusPending, ExpiresAt: time.Now().Add(time.Hour)}
		if err := database.DB.Create(&leftover).Error; err != nil {
			t.Fatal(err)
		}
		defer func() {
			expect(t, call(t, "POST", "/invitations/"+leftover.ID+"/accept", member.Token, "", nil), http.StatusNotFound)
		}()
		expect(t, call(t, "DELETE", "/workspaces/"+ws+"/members/"+member.ID, owner.Token, "", nil), http.StatusOK)
		expect(t, call(t, "DELETE", "/workspaces/"+ws+"/members/"+member.ID, owner.Token, "", nil), http.StatusNotFound)
		expect(t, call(t, "GET", "/workspaces/"+ws+"/members", member.Token, "", nil), http.StatusForbidden)
	})

	t.Run("member leaves", func(t *testing.T) {
		id := invite(t, owner, member, ws)
		expect(t, call(t, "POST", "/invitations/"+id+"/accept", member.Token, "", nil), http.StatusOK)
		expect(t, call(t, "POST", "/workspaces/"+ws+"/leave", member.Token, "", nil), http.StatusOK)
		if isMember(ws, member.ID) {
			t.Fatal("still a member after leaving")
		}
	})

	// --- delete ---

	t.Run("owner deletes workspace and its data", func(t *testing.T) {
		invite(t, owner, outsider, ws) // a pending invitation that should go too
		expect(t, call(t, "DELETE", "/workspaces/"+ws, owner.Token, "", nil), http.StatusOK)

		var events, invites, members int64
		database.DB.Model(&models.Event{}).Where("workspace_id = ?", ws).Count(&events)
		database.DB.Model(&models.WorkspaceInvitation{}).Where("workspace_id = ?", ws).Count(&invites)
		database.DB.Table("workspace_members").Where("workspace_id = ?", ws).Count(&members)
		if events+invites+members != 0 {
			t.Fatalf("left behind: %d events, %d invitations, %d members", events, invites, members)
		}
		r := call(t, "GET", "/workspaces", owner.Token, "", nil)
		if findBy(list(r.Body, "workspaces"), "id", ws) != nil {
			t.Fatalf("deleted workspace still listed: %s", r.Raw)
		}
		expect(t, call(t, "DELETE", "/workspaces/"+ws, owner.Token, "", nil), http.StatusNotFound)
	})
}
