package controllers

import (
	"net/http"
	"strings"
	"encoding/json"
	"forum/src/models"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"golang.org/x/oauth2/github"
	"github.com/gofrs/uuid"

)

var (
	googleOAuthConf = &oauth2.Config{
		ClientID:     "YOUR_GOOGLE_CLIENT_ID",
		ClientSecret: "YOUR_GOOGLE_CLIENT_SECRET",
		RedirectURL:  "http://localhost:8080/auth/google/callback",
		Scopes:       []string{"email", "profile"},
		Endpoint:     google.Endpoint,
	}
	githubOAuthConf = &oauth2.Config{
		ClientID:     "YOUR_GITHUB_CLIENT_ID",
		ClientSecret: "YOUR_GITHUB_CLIENT_SECRET",
		RedirectURL:  "http://localhost:8080/auth/github/callback",
		Scopes:       []string{"user:email", "read:user"},
		Endpoint:     github.Endpoint,
	}
)

func handleGoogleLogin(data models.ResponseStruct) {
    if strings.HasSuffix(data.Request.RequestURI, "/callback") {
        handleGoogleCallback(data)
    } else {
        initiateGoogleLogin(data)
    }
}

func handleGitHubLogin(data models.ResponseStruct) {
    if strings.HasSuffix(data.Request.RequestURI, "/callback") {
        handleGitHubCallback(data)
    } else {
        initiateGitHubLogin(data)
    }
}

func initiateGoogleLogin(data models.ResponseStruct) {
	state, _ := uuid.NewV4()
	http.Redirect(data.Response, data.Request, googleOAuthConf.AuthCodeURL(state.String()), http.StatusTemporaryRedirect)
}

func initiateGitHubLogin(data models.ResponseStruct) {
	state, _ := uuid.NewV4()
	http.Redirect(data.Response, data.Request, githubOAuthConf.AuthCodeURL(state.String()), http.StatusTemporaryRedirect)
}

func handleGoogleCallback(data models.ResponseStruct) {
	token, err := googleOAuthConf.Exchange(data.Request.Context(), data.Request.URL.Query().Get("code"))
	resp, err := googleOAuthConf.Client(data.Request.Context(), token).Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil || resp == nil {
		http.Redirect(data.Response, data.Request, "/user/login", http.StatusTemporaryRedirect)
		return
	}
	defer resp.Body.Close()
	var info struct{ ID, Email, Name string }
	json.NewDecoder(resp.Body).Decode(&info)
	createOrLoginUser(data, "google", info.ID, info.Email, info.Name)
}

func handleGitHubCallback(data models.ResponseStruct) {
	token, err := githubOAuthConf.Exchange(data.Request.Context(), data.Request.URL.Query().Get("code"))
	resp, err := githubOAuthConf.Client(data.Request.Context(), token).Get("https://api.github.com/user")
	if err != nil || resp == nil {
		http.Redirect(data.Response, data.Request, "/user/login", http.StatusTemporaryRedirect)
		return
	}
	defer resp.Body.Close()
	var info struct{ ID, Login string }
	json.NewDecoder(resp.Body).Decode(&info)
	createOrLoginUser(data, "github", info.ID, "", info.Login)
}

func createOrLoginUser(data models.ResponseStruct, provider, oauthID, email, username string) {
	user, _ := models.GetUserByOAuth(provider, oauthID)
	if user.Id == 0 {
		user = models.User{
			Username:      username,
			Email:         email,
			OAuthProvider: provider,
			OAuthId:       oauthID,
		}
		err := user.AddOAuth()
		if err != nil {
			http.Redirect(data.Response, data.Request, "/user/login", http.StatusTemporaryRedirect)
			return
		}
		user, err = models.GetUserByOAuth(provider, oauthID)
		if err != nil {
			http.Redirect(data.Response, data.Request, "/user/login", http.StatusTemporaryRedirect)
			return
		}
	}
	session, _ := uuid.NewV4()
	user.SetUserSession(session.String())
	http.SetCookie(data.Response, &http.Cookie{
		Name:  "__Host-FRMSessionID",
		Value: session.String(),
		Path:  "/",
	})
	http.Redirect(data.Response, data.Request, "/", http.StatusSeeOther)
}