package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
)

func TestAUserCanRegister(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Ada Lovelace"},
		"email":                 {"ada@example.com"},
		"password":              {"password123"},
		"password_confirmation": {"password123"},
	}).AssertRedirect("/dashboard").AssertAuthenticated()

	client.AssertDatabaseHas("users", db.Values{
		"name":  "Ada Lovelace",
		"email": "ada@example.com",
	})

	user, err := model.Query[models.User]().Where("email", "=", "ada@example.com").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if !hash.Check("password123", user.Password) {
		t.Error("expected the registered user's password to be hashed and to match")
	}
}

func TestRegistrationRequiresValidInput(t *testing.T) {
	client := tests.New(t)

	client.From("/register").Post("/register", url.Values{
		"name":                  {""},
		"email":                 {"not-an-email"},
		"password":              {"short"},
		"password_confirmation": {"different"},
	}).AssertRedirectBackWithErrors("name", "email", "password")
}

func TestAUserCanLogInAndOut(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	plainPassword := "password123"
	hashed, err := hash.Make(client.Context(), plainPassword)
	if err != nil {
		t.Fatal(err)
	}
	user.Password = hashed
	if err := model.Save(client.Context(), &user); err != nil {
		t.Fatal(err)
	}

	client.Post("/login", url.Values{
		"email":    {user.Email},
		"password": {plainPassword},
		"remember": {"false"},
	}).AssertRedirect("/dashboard").AssertAuthenticatedAs(&user)

	client.Post("/logout", nil).AssertRedirect("/").AssertGuest()
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)

	client.From("/login").Post("/login", url.Values{
		"email":    {"missing@example.com"},
		"password": {"wrong-password"},
	}).AssertRedirectBackWithErrors("email").AssertGuest()
}

func TestDashboardRequiresAuthentication(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}
