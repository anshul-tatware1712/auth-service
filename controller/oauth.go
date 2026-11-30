package controller

import (
	"auth-service/middleware"
	"auth-service/services"
	"auth-service/utils"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

const oauthStateCookie = "oauth_state"

type OAuthController struct {
	UserService services.UserService
	GoogleOAuth oauth2.Config
}

func NewOAuthController(us services.UserService, googleOAuth oauth2.Config) *OAuthController {
	return &OAuthController{UserService: us, GoogleOAuth: googleOAuth}
}

func (oc *OAuthController) GoogleLogin(w http.ResponseWriter, r *http.Request) error {
	state, err := randomState()
	if err != nil {
		return err
	}
	http.SetCookie(w, &http.Cookie{
		Name:     oauthStateCookie,
		Value:    state,
		Path:     "/",
		MaxAge:   int((5 * time.Minute).Seconds()),
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	http.Redirect(w, r, oc.GoogleOAuth.AuthCodeURL(state), http.StatusSeeOther)
	return nil
}

type googleUserInfo struct {
	Email string `json:"email"`
	Name  string `json:"name"`
}

func (oc *OAuthController) GoogleCallback(w http.ResponseWriter, r *http.Request) error {
	stateCookie, err := r.Cookie(oauthStateCookie)
	if err != nil || r.URL.Query().Get("state") != stateCookie.Value {
		return middleware.NewHTTPError(http.StatusBadRequest, "invalid oauth state")
	}
	http.SetCookie(w, &http.Cookie{Name: oauthStateCookie, Value: "", Path: "/", MaxAge: -1})

	code := r.URL.Query().Get("code")
	if code == "" {
		return middleware.NewHTTPError(http.StatusBadRequest, "missing code")
	}

	token, err := oc.GoogleOAuth.Exchange(r.Context(), code)
	if err != nil {
		return middleware.NewHTTPError(http.StatusUnauthorized, "code exchange failed")
	}

	resp, err := oc.GoogleOAuth.Client(r.Context(), token).Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var info googleUserInfo
	if err := json.NewDecoder(resp.Body).Decode(&info); err != nil || info.Email == "" {
		return middleware.NewHTTPError(http.StatusBadGateway, "failed to read google profile")
	}

	tokens, err := oc.UserService.LoginWithGoogle(info.Email, info.Name)
	if err != nil {
		return err
	}
	return utils.WriteJsonToSuccessResponse(w, tokens)
}

func randomState() (string, error) {
	raw := make([]byte, 16)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return hex.EncodeToString(raw), nil
}
