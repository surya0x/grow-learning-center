package feature_test

import (
	"testing"

	"app/tests"
)

func TestHomeRendersLandingForGuests(t *testing.T) {
	client := tests.New(t)

	client.Get("/").AssertOK().AssertInertia("Landing")
}

func TestLoginPageRenders(t *testing.T) {
	client := tests.New(t)

	client.Get("/login").AssertOK().AssertInertia("Auth/Login")
}

func TestGuestsCannotOpenDashboard(t *testing.T) {
	client := tests.New(t)

	client.Get("/dashboard").AssertRedirect("/login")
}
