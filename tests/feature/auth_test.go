package feature_test

import (
	"net/url"
	"testing"

	"app/database/factories"
	"app/tests"
)

func TestTheLoginAndRegisterPagesRender(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Login")
	client.Get("/register").AssertOK().AssertInertia("Register")
}

func TestVisitorsCanRegisterThenLogOutAndBackIn(t *testing.T) {
	client := tests.New(t)

	client.Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {"Ada@Example.com"},
		"password":              {"correct-horse"},
		"password_confirmation": {"correct-horse"},
	}).AssertRedirectToRoute("home").AssertAuthenticated()

	client.Post("/logout", nil).AssertRedirectToRoute("home").AssertGuest()

	client.Post("/login", url.Values{
		"email":    {"ada@example.com"},
		"password": {"correct-horse"},
	}).AssertRedirectToRoute("home").AssertAuthenticated()
}

func TestRegistrationRejectsInvalidInput(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/register", url.Values{
		"name":                  {"Ada"},
		"email":                 {user.Email},
		"password":              {"correct-horse"},
		"password_confirmation": {"different"},
	}).AssertInvalid("email", "password").AssertGuest()
}

func TestLoginRejectsAWrongPassword(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"wrong"}}).
		AssertInvalid("email").
		AssertGuest()
}

func TestGuestsReturnToTheTableAfterLoggingIn(t *testing.T) {
	client := tests.New(t)
	user := client.Create(factories.User)

	client.Get("/tables/7").AssertRedirectToRoute("login")

	client.Post("/login", url.Values{"email": {user.Email}, "password": {"password"}}).
		AssertRedirectToRoute("tables.show", 7).
		AssertAuthenticatedAs(&user)
}
