package auth

import (
	"errors"
	"strings"
	"testing"
)

func TestCookieSignAndParse(t *testing.T) {
	userID, err := GenerateUserID()
	if err != nil {
		t.Fatalf("GenerateUserID failed: %v", err)
	}
	if userID == "" {
		t.Fatal("expected non-empty userID")
	}

	cookie := NewCookie(userID)
	if cookie.Name != CookieName {
		t.Fatalf("expected cookie name %q, got %q", CookieName, cookie.Name)
	}

	parsedID, err := ParseCookie(cookie.Value)
	if err != nil {
		t.Fatalf("ParseCookie failed: %v", err)
	}
	if parsedID != userID {
		t.Fatalf("expected userID %q, got %q", userID, parsedID)
	}
}

func TestParseCookieTamperedSignature(t *testing.T) {
	cookie := NewCookie("user-123")
	parts := strings.Split(cookie.Value, ":")
	tampered := parts[0] + ":deadbeef"

	_, err := ParseCookie(tampered)
	if !errors.Is(err, ErrInvalidSignature) {
		t.Fatalf("expected ErrInvalidSignature, got %v", err)
	}
}

func TestParseCookieMissingUserID(t *testing.T) {
	cases := []string{
		"",
		"invalid-format",
		":abcdef",
		"user-123:",
	}

	for _, value := range cases {
		_, err := ParseCookie(value)
		if !errors.Is(err, ErrNoUserID) {
			t.Errorf("ParseCookie(%q): expected ErrNoUserID, got %v", value, err)
		}
	}
}
