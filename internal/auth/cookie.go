package auth

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"net/http"
	"strings"
)

const (
	CookieName = "user_id"
	secretKey  = "super-secret-key"
)

var (
	ErrNoUserID         = errors.New("cookie does not contain user id")
	ErrInvalidSignature = errors.New("invalid cookie signature")
)

func GenerateUserID() (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func Sign(userID string) string {
	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(userID))
	return hex.EncodeToString(h.Sum(nil))
}

func NewCookie(userID string) *http.Cookie {
	return &http.Cookie{
		Name:     CookieName,
		Value:    userID + ":" + Sign(userID),
		Path:     "/",
		HttpOnly: true,
	}
}

func ParseCookie(value string) (string, error) {
	parts := strings.Split(value, ":")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", ErrNoUserID
	}

	userID := parts[0]
	actualSig, err := hex.DecodeString(parts[1])
	if err != nil {
		return "", ErrInvalidSignature
	}

	h := hmac.New(sha256.New, []byte(secretKey))
	h.Write([]byte(userID))
	expectedSig := h.Sum(nil)

	if !hmac.Equal(expectedSig, actualSig) {
		return "", ErrInvalidSignature
	}

	return userID, nil
}
