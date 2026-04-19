package controllers

import (
	"net/http"
	"strings"
	"src/models"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	github "github.com/google/go-github/v42/github"
	"golang.org/x/oauth2/github"
	"google/uuid"

)

// configuration for OAuth providers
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

var stateMap = make(map[string]string)

// initiateGoogleLogin redirects user to Google for authentication
func initiateGoogleLogin(data models.ResponseStruct) {
	state := uuid.NewV4()
	stateMap[state.String()] = "google"
	url := googleOAuthConf.AuthCodeURL(state.String())
	http.Redirect(data.Response, data.Request, url, http.StatusTemporaryRedirect)
}

// initiateGitHubLogin redirects user to GitHub for authentication
func initiateGitHubLogin(data models.ResponseStruct) {
	state := uuid.NewV4()
	stateMap[state.String()] = "github"
	url := githubOAuthConf.AuthCodeURL(state.String())
	http.Redirect(data.Response, data.Request, url, http.StatusTemporaryRedirect)
}