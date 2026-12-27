package tests

import (
	"net/http"
	"strings"
	"testing"
)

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
