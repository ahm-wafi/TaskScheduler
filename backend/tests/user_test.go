package tests

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"backend/internal/app/rest_api/database"
	"backend/internal/app/rest_api/models"

	"github.com/golang-jwt/jwt/v5"
)

func TestSignupPasswordLength(t *testing.T) {
	const email = "wstest-badpassword@example.com"
	for _, password := range []string{"a", "1234567", strings.Repeat("a", 73)} {
		r := call(t, "POST", "/users/signup", "", "", map[string]string{
			"first_name": "Test", "last_name": "Password", "email": email, "password": password,
		})
		if r.Code == http.StatusCreated {
			t.Cleanup(func() { deleteUser(str(r.Body, "user_id")) })
		}
		expect(t, r, http.StatusBadRequest)
	}
	var count int64
	if err := database.DB.Model(&models.User{}).Where("email = ?", email).Count(&count).Error; err != nil || count != 0 {
		t.Fatalf("rejected sign-ups created %d users (err %v)", count, err)
	}
}

// Sign-up and invitations ignore capitals in emails, so login must too.
func TestLoginIgnoresEmailCase(t *testing.T) {
	u := newUser(t, "MixedCase") // signs up as wstest-...-MixedCase@example.com
	login := func(email, password string) resp {
		return call(t, "POST", "/users/login", "", "", map[string]string{"email": email, "password": password})
	}
	for _, email := range []string{strings.ToLower(u.Email), strings.ToUpper(u.Email), " " + u.Email + " "} {
		r := login(email, "Secret123!")
		expect(t, r, http.StatusOK)
		if str(r.Body, "token") == "" {
			t.Fatalf("login as %q returned no token: %s", email, r.Raw)
		}
	}
	expect(t, login(strings.ToLower(u.Email), "wrong-password"), http.StatusUnauthorized)
}

// Tokens signed with a secret anyone could guess must not be accepted.
func TestForgedTokensAreRejected(t *testing.T) {
	u := newUser(t, "forged")
	expect(t, call(t, "GET", "/users", u.Token, "", nil), http.StatusOK)
	for _, secret := range []string{"", "default-secret-change-in-production"} {
		forged, err := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
			"user": map[string]any{"id": u.ID},
			"exp":  time.Now().Add(time.Hour).Unix(),
		}).SignedString([]byte(secret))
		if err != nil {
			t.Fatal(err)
		}
		expect(t, call(t, "GET", "/users", forged, "", nil), http.StatusUnauthorized)
	}
}

func TestUserProfile(t *testing.T) {
	u := newUser(t, "profile")
	login := func(password string) int {
		return call(t, "POST", "/users/login", "", "", map[string]string{"email": u.Email, "password": password}).Code
	}
	changePassword := func(current, next string) resp {
		return call(t, "PUT", "/users/password", u.Token, "", map[string]string{"current_password": current, "new_password": next})
	}

	t.Run("needs login", func(t *testing.T) {
		expect(t, call(t, "PUT", "/users", "", "", map[string]string{"first_name": "a", "last_name": "b"}), http.StatusUnauthorized)
		expect(t, call(t, "PUT", "/users/password", "", "", map[string]string{}), http.StatusUnauthorized)
	})

	t.Run("updates only the name", func(t *testing.T) {
		r := call(t, "PUT", "/users", u.Token, "", map[string]any{
			"first_name": "  Ada ", "last_name": "Lovelace", "email": "hijack@example.com", "is_email_verified": false,
		})
		expect(t, r, http.StatusOK)
		r = call(t, "GET", "/users", u.Token, "", nil)
		if str(r.Body, "first_name") != "Ada" || str(r.Body, "last_name") != "Lovelace" ||
			str(r.Body, "email") != u.Email || r.Body["is_email_verified"] != true {
			t.Fatalf("unexpected profile: %s", r.Raw)
		}
		if strings.Contains(r.Raw, "password") {
			t.Fatalf("profile exposes password data: %s", r.Raw)
		}
	})

	t.Run("rejects blank and long names", func(t *testing.T) {
		expect(t, call(t, "PUT", "/users", u.Token, "", map[string]string{"first_name": " ", "last_name": "b"}), http.StatusBadRequest)
		expect(t, call(t, "PUT", "/users", u.Token, "", map[string]string{"first_name": strings.Repeat("a", 51), "last_name": "b"}), http.StatusBadRequest)
	})

	t.Run("changes the password", func(t *testing.T) {
		expect(t, changePassword("wrong", "NewSecret123!"), http.StatusBadRequest)
		expect(t, changePassword("Secret123!", "short"), http.StatusBadRequest)
		expect(t, changePassword("Secret123!", strings.Repeat("a", 73)), http.StatusBadRequest)
		if login("Secret123!") != http.StatusOK {
			t.Fatal("a rejected change altered the password")
		}
		expect(t, changePassword("Secret123!", "NewSecret123!"), http.StatusOK)
		if login("Secret123!") != http.StatusUnauthorized || login("NewSecret123!") != http.StatusOK {
			t.Fatal("want only the new password to work")
		}
	})
}
