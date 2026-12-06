package app

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"

	"shortener/internal/auth"
	"shortener/internal/storage"
)

type App struct {
	store   *storage.MemoryStorage
	baseURL string
	mux     *http.ServeMux
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	Result string `json:"result"`
}

func New(store *storage.MemoryStorage, baseURL string) *App {
	a := &App{
		store:   store,
		baseURL: strings.TrimRight(baseURL, "/"),
		mux:     http.NewServeMux(),
	}

	a.mux.HandleFunc("POST /api/shorten", a.handleShorten)
	a.mux.HandleFunc("GET /api/user/urls", a.handleUserURLs)
	a.mux.HandleFunc("GET /{id}", a.handleRedirect)

	return a
}

func (a *App) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	a.mux.ServeHTTP(w, r)
}

func (a *App) handleShorten(w http.ResponseWriter, r *http.Request) {
	defer r.Body.Close()

	var req shortenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid request body", http.StatusBadRequest)
		return
	}

	rawURL := strings.TrimSpace(req.URL)
	if !isValidURL(rawURL) {
		http.Error(w, "invalid url", http.StatusBadRequest)
		return
	}

	userID, err := a.getOrCreateUser(w, r)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	shortURL, err := a.store.Save(userID, rawURL, a.baseURL)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(shortenResponse{Result: shortURL})
}

func (a *App) handleRedirect(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	originalURL, ok := a.store.GetByID(id)
	if !ok {
		http.NotFound(w, r)
		return
	}

	http.Redirect(w, r, originalURL, http.StatusTemporaryRedirect)
}

func (a *App) handleUserURLs(w http.ResponseWriter, r *http.Request) {
	cookie, err := r.Cookie(auth.CookieName)
	if err != nil {
		if errors.Is(err, http.ErrNoCookie) {
			if _, err := a.issueNewUser(w); err != nil {
				http.Error(w, "internal server error", http.StatusInternalServerError)
				return
			}
			w.WriteHeader(http.StatusNoContent)
			return
		}
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	userID, err := auth.ParseCookie(cookie.Value)
	if err != nil {
		if errors.Is(err, auth.ErrNoUserID) {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		if _, err := a.issueNewUser(w); err != nil {
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
		return
	}

	urls := a.store.GetByUser(userID)
	if len(urls) == 0 {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(urls)
}

func (a *App) getOrCreateUser(w http.ResponseWriter, r *http.Request) (string, error) {
	cookie, err := r.Cookie(auth.CookieName)
	if err == nil {
		if userID, err := auth.ParseCookie(cookie.Value); err == nil {
			return userID, nil
		}
	}

	return a.issueNewUser(w)
}

func (a *App) issueNewUser(w http.ResponseWriter) (string, error) {
	userID, err := auth.GenerateUserID()
	if err != nil {
		return "", err
	}

	http.SetCookie(w, auth.NewCookie(userID))
	return userID, nil
}

func isValidURL(rawURL string) bool {
	if rawURL == "" {
		return false
	}
	u, err := url.ParseRequestURI(rawURL)
	if err != nil {
		return false
	}
	return (u.Scheme == "http" || u.Scheme == "https") && u.Host != ""
}
