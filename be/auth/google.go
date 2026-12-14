package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"net/http"
	"os"

	"github.com/bidoof7/chat-with-me/model"
	"github.com/bidoof7/chat-with-me/repository"
	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
)

const (
	stateCookieName    = "google_oauth_state"
	verifierCookieName = "google_pkce_verifier"
)

type GoogleAuth struct {
	config   *oauth2.Config
	verifier *oidc.IDTokenVerifier
	secure   bool
	userRepo *repository.UserRepository
}

type GoogleUser struct {
	Sub           string `json:"sub"`
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Name          string `json:"name"`
	Picture       string `json:"picture"`
}

func NewGoogleAuth(ctx context.Context, userRepo *repository.UserRepository) (*GoogleAuth, error) {
	clientID := os.Getenv("GOOGLE_CLIENT_ID")
	clientSecret := os.Getenv("GOOGLE_CLIENT_SECRET")
	redirectURL := os.Getenv("GOOGLE_REDIRECT_URL")

	if clientID == "" || clientSecret == "" || redirectURL == "" {
		return nil, errors.New("missing Google OAuth environment variables")
	}

	provider, err := oidc.NewProvider(ctx, "https://accounts.google.com")
	if err != nil {
		return nil, err
	}

	config := &oauth2.Config{
		ClientID:     clientID,
		ClientSecret: clientSecret,
		RedirectURL:  redirectURL,
		Endpoint:     google.Endpoint,
		Scopes: []string{
			oidc.ScopeOpenID,
			"email",
			"profile",
		},
	}

	return &GoogleAuth{
		config: config,
		verifier: provider.Verifier(&oidc.Config{
			ClientID: clientID,
		}),
		secure:   os.Getenv("APP_ENV") == "production",
		userRepo: userRepo,
	}, nil
}

func randomState() (string, error) {
	b := make([]byte, 32)

	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}

func (g *GoogleAuth) Login(w http.ResponseWriter, r *http.Request) {
	state, err := randomState()
	if err != nil {
		http.Error(w, "Could not generate OAuth state", http.StatusInternalServerError)
		return
	}

	verifier := oauth2.GenerateVerifier()

	cookieOptions := func(name, value string) *http.Cookie {
		return &http.Cookie{
			Name:     name,
			Value:    value,
			Path:     "/auth/google",
			HttpOnly: true,
			Secure:   g.secure,
			SameSite: http.SameSiteLaxMode,
			MaxAge:   300,
		}
	}

	http.SetCookie(w, cookieOptions(stateCookieName, state))
	http.SetCookie(w, cookieOptions(verifierCookieName, verifier))

	url := g.config.AuthCodeURL(
		state,
		oauth2.S256ChallengeOption(verifier),
	)

	http.Redirect(w, r, url, http.StatusTemporaryRedirect)
}

func (g *GoogleAuth) Callback(w http.ResponseWriter, r *http.Request) {
	stateCookie, err := r.Cookie(stateCookieName)
	if err != nil {
		http.Error(w, "Missing OAuth state cookie", http.StatusBadRequest)
		return
	}

	verifierCookie, err := r.Cookie(verifierCookieName)
	if err != nil {
		http.Error(w, "Missing PKCE verifier cookie", http.StatusBadRequest)
		return
	}

	defer func() {
		for _, name := range []string{
			stateCookieName,
			verifierCookieName,
		} {
			http.SetCookie(w, &http.Cookie{
				Name:     name,
				Value:    "",
				Path:     "/auth/google",
				HttpOnly: true,
				Secure:   g.secure,
				SameSite: http.SameSiteLaxMode,
				MaxAge:   -1,
			})
		}
	}()

	if subtle.ConstantTimeCompare(
		[]byte(stateCookie.Value),
		[]byte(r.URL.Query().Get("state")),
	) != 1 {
		http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
		return
	}

	if providerError := r.URL.Query().Get("error"); providerError != "" {
		http.Error(w, "Google authentication was cancelled or denied", http.StatusUnauthorized)
		return
	}

	code := r.URL.Query().Get("code")
	if code == "" {
		http.Error(w, "Missing authorization code", http.StatusBadRequest)
		return
	}

	token, err := g.config.Exchange(
		r.Context(),
		code,
		oauth2.VerifierOption(verifierCookie.Value),
	)
	if err != nil {
		http.Error(w, "Could not exchange authorization code", http.StatusUnauthorized)
		return
	}

	rawIDToken, ok := token.Extra("id_token").(string)
	if !ok {
		http.Error(w, "Missing Google ID token", http.StatusUnauthorized)
		return
	}

	idToken, err := g.verifier.Verify(r.Context(), rawIDToken)
	if err != nil {
		http.Error(w, "Invalid Google ID token", http.StatusUnauthorized)
		return
	}

	var user GoogleUser
	if err := idToken.Claims(&user); err != nil {
		http.Error(w, "Could not read Google user claims", http.StatusInternalServerError)
		return
	}

	if user.Sub == "" || user.Email == "" || !user.EmailVerified {
		http.Error(w, "Google account information is incomplete or unverified", http.StatusUnauthorized)
		return
	}

	googleUser := model.User{
		GoogleSub: user.Sub,
		Email:     user.Email,
		Name:      user.Name,
		Picture:   user.Picture,
	}

	appUser, err := g.userRepo.FindOrCreateByGoogleSub(
		r.Context(),
		googleUser,
	)
	if err != nil {
		http.Error(
			w,
			"Failed to create or retrieve user",
			http.StatusInternalServerError,
		)
		return
	}

	appToken, err := GenerateJWT(appUser.ID.Hex())
	if err != nil {
		http.Error(w, "Could not generate authentication token", http.StatusInternalServerError)
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "access_token",
		Value:    appToken,
		Path:     "/",
		HttpOnly: true,
		Secure:   g.secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   24 * 60 * 60,
	})

	frontendURL := os.Getenv("FRONTEND_URL")

	if frontendURL == "" {
		http.Error(w, "Frontend URL is not configured", http.StatusInternalServerError)
		return
	}

	http.Redirect(w, r, frontendURL, http.StatusSeeOther)
}
