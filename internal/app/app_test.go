package app

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

func newTestApp() *App {
	return New(storage.NewMemoryStorage(), "http://localhost:8080")
}

func findUserCookie(cookies []*http.Cookie) *http.Cookie {
	for _, c := range cookies {
		if c.Name == auth.CookieName {
			return c
		}
	}
	return nil
}

func TestShortenAndRedirect(t *testing.T) {
	a := newTestApp()

	body := bytes.NewBufferString(`{"url":"https://example.com/some/long/path"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/shorten", body)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("expected status %d, got %d", http.StatusCreated, rec.Code)
	}

	cookie := findUserCookie(rec.Result().Cookies())
	if cookie == nil {
		t.Fatal("expected user cookie to be set for new user")
	}
	if _, err := auth.ParseCookie(cookie.Value); err != nil {
		t.Fatalf("expected valid signed cookie, got error: %v", err)
	}

	var resp shortenResponse
	if err := json.NewDecoder(rec.Body).Decode(&resp); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if !strings.HasPrefix(resp.Result, "http://localhost:8080/") {
		t.Fatalf("unexpected short url: %q", resp.Result)
	}

	id := strings.TrimPrefix(resp.Result, "http://localhost:8080/")

	redirectReq := httptest.NewRequest(http.MethodGet, "/"+id, nil)
	redirectRec := httptest.NewRecorder()
	a.ServeHTTP(redirectRec, redirectReq)

	if redirectRec.Code != http.StatusTemporaryRedirect {
		t.Fatalf("expected status %d, got %d", http.StatusTemporaryRedirect, redirectRec.Code)
	}
	location := redirectRec.Header().Get("Location")
	if location != "https://example.com/some/long/path" {
		t.Fatalf("expected Location %q, got %q", "https://example.com/some/long/path", location)
	}
}

func TestRedirectNotFound(t *testing.T) {
	a := newTestApp()

	req := httptest.NewRequest(http.MethodGet, "/unknown-id", nil)
	rec := httptest.NewRecorder()
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected status %d, got %d", http.StatusNotFound, rec.Code)
	}
}

func TestShortenBadRequest(t *testing.T) {
	a := newTestApp()

	cases := []string{
		`{invalid json`,
		`{"url":""}`,
		`{"url":"not-a-url"}`,
	}

	for _, payload := range cases {
		req := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewBufferString(payload))
		rec := httptest.NewRecorder()
		a.ServeHTTP(rec, req)

		if rec.Code != http.StatusBadRequest {
			t.Errorf("payload %s: expected status %d, got %d", payload, http.StatusBadRequest, rec.Code)
		}
	}
}

func TestUserURLsIsolation(t *testing.T) {
	a := newTestApp()

	req1 := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewBufferString(`{"url":"https://example.com/first"}`))
	rec1 := httptest.NewRecorder()
	a.ServeHTTP(rec1, req1)
	user1Cookie := findUserCookie(rec1.Result().Cookies())
	if user1Cookie == nil {
		t.Fatal("expected cookie for user 1")
	}

	req1Second := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewBufferString(`{"url":"https://example.com/second"}`))
	req1Second.AddCookie(user1Cookie)
	rec1Second := httptest.NewRecorder()
	a.ServeHTTP(rec1Second, req1Second)

	req2 := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewBufferString(`{"url":"https://other.example.com/page"}`))
	rec2 := httptest.NewRecorder()
	a.ServeHTTP(rec2, req2)
	user2Cookie := findUserCookie(rec2.Result().Cookies())
	if user2Cookie == nil {
		t.Fatal("expected cookie for user 2")
	}

	listReq := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	listReq.AddCookie(user1Cookie)
	listRec := httptest.NewRecorder()
	a.ServeHTTP(listRec, listReq)

	if listRec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, listRec.Code)
	}

	var urls []storage.UserURL
	if err := json.NewDecoder(listRec.Body).Decode(&urls); err != nil {
		t.Fatalf("failed to decode user urls: %v", err)
	}
	if len(urls) != 2 {
		t.Fatalf("expected 2 urls for user 1, got %d", len(urls))
	}
	if urls[0].OriginalURL != "https://example.com/first" || urls[1].OriginalURL != "https://example.com/second" {
		t.Fatalf("unexpected urls for user 1: %+v", urls)
	}

	listReq2 := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	listReq2.AddCookie(user2Cookie)
	listRec2 := httptest.NewRecorder()
	a.ServeHTTP(listRec2, listReq2)

	if listRec2.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, listRec2.Code)
	}
	var urls2 []storage.UserURL
	if err := json.NewDecoder(listRec2.Body).Decode(&urls2); err != nil {
		t.Fatalf("failed to decode user 2 urls: %v", err)
	}
	if len(urls2) != 1 || urls2[0].OriginalURL != "https://other.example.com/page" {
		t.Fatalf("unexpected urls for user 2: %+v", urls2)
	}
}

func TestUserURLsNoContent(t *testing.T) {
	a := newTestApp()

	req := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	rec := httptest.NewRecorder()
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}

	cookie := findUserCookie(rec.Result().Cookies())
	if cookie == nil {
		t.Fatal("expected new cookie when none provided")
	}

	req2 := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	req2.AddCookie(cookie)
	rec2 := httptest.NewRecorder()
	a.ServeHTTP(rec2, req2)

	if rec2.Code != http.StatusNoContent {
		t.Fatalf("expected status %d for user without urls, got %d", http.StatusNoContent, rec2.Code)
	}
}

func TestUserURLsUnauthorizedWithoutUserID(t *testing.T) {
	a := newTestApp()

	cases := []string{
		"",
		"broken-cookie",
		":123456",
	}

	for _, val := range cases {
		req := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
		req.AddCookie(&http.Cookie{Name: auth.CookieName, Value: val})
		rec := httptest.NewRecorder()
		a.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnauthorized {
			t.Errorf("cookie %q: expected status %d, got %d", val, http.StatusUnauthorized, rec.Code)
		}
	}
}

func TestUserURLsTamperedSignatureIssuesNewCookie(t *testing.T) {
	a := newTestApp()

	req1 := httptest.NewRequest(http.MethodPost, "/api/shorten", bytes.NewBufferString(`{"url":"https://example.com/secret"}`))
	rec1 := httptest.NewRecorder()
	a.ServeHTTP(rec1, req1)
	validCookie := findUserCookie(rec1.Result().Cookies())
	if validCookie == nil {
		t.Fatal("expected cookie")
	}

	parts := strings.Split(validCookie.Value, ":")
	tamperedCookie := &http.Cookie{
		Name:  auth.CookieName,
		Value: parts[0] + ":0000000000000000",
	}

	req := httptest.NewRequest(http.MethodGet, "/api/user/urls", nil)
	req.AddCookie(tamperedCookie)
	rec := httptest.NewRecorder()
	a.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected status %d, got %d", http.StatusNoContent, rec.Code)
	}
	newCookie := findUserCookie(rec.Result().Cookies())
	if newCookie == nil {
		t.Fatal("expected new cookie to be issued on invalid signature")
	}
	if newCookie.Value == validCookie.Value {
		t.Fatal("expected a different cookie value")
	}
}
