package controllers

import (
	"net/http"
	"strings"
	"encoding/json"
	"log"
	"os"
	"forum/src/models"
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/google"
	"golang.org/x/oauth2/github"
	"github.com/gofrs/uuid"

)

var (
	googleOAuthConf = &oauth2.Config{
		ClientID:     os.Getenv("GOOGLE_CLIENT_ID"),
		ClientSecret: os.Getenv("GOOGLE_CLIENT_SECRET"),
		RedirectURL:  "http://localhost:8080/auth/google/callback",
		Scopes:       []string{"email", "profile"},
		Endpoint:     google.Endpoint,
	}
	githubOAuthConf = &oauth2.Config{
		ClientID:     os.Getenv("GITHUB_CLIENT_ID"),
		ClientSecret: os.Getenv("GITHUB_CLIENT_SECRET"),
		RedirectURL:  "http://localhost:8080/auth/github/callback",
		Scopes:       []string{"user:email", "read:user"},
		Endpoint:     github.Endpoint,
	}
)

const mockOAuth = true // Set to false to disable mock OAuth for testing

func handleGoogleLogin(data models.ResponseStruct) {
	if mockOAuth {
		handleGoogleMock(data)
		return
	}
	if strings.HasSuffix(data.Request.RequestURI, "/callback") {
		handleGoogleCallback(data)
	} else {
		state, _ := uuid.NewV4()
		http.Redirect(data.Response, data.Request, googleOAuthConf.AuthCodeURL(state.String()), http.StatusTemporaryRedirect)
	}
}

func handleGitHubLogin(data models.ResponseStruct) {
	if mockOAuth {
		handleGitHubMock(data)
		return
	}
	if strings.HasSuffix(data.Request.RequestURI, "/callback") {
		handleGitHubCallback(data)
	} else {
		state, _ := uuid.NewV4()
		http.Redirect(data.Response, data.Request, githubOAuthConf.AuthCodeURL(state.String()), http.StatusTemporaryRedirect)
	}
}

func handleGoogleMock(data models.ResponseStruct) {
	log.Printf("MOCK: Google login")
	state, _ := uuid.NewV4()
	createOrLoginUser(data, "google", "mock_google_"+state.String(), "test@google.com", "GoogleTestUser")
}

func handleGitHubMock(data models.ResponseStruct) {
	log.Printf("MOCK: GitHub login")
	state, _ := uuid.NewV4()
	createOrLoginUser(data, "github", "mock_github_"+state.String(), "test@github.com", "GitHubTestUser")
}

func handleGoogleCallback(data models.ResponseStruct) {
	token, err := googleOAuthConf.Exchange(data.Request.Context(), data.Request.URL.Query().Get("code"))
	resp, err := googleOAuthConf.Client(data.Request.Context(), token).Get("https://www.googleapis.com/oauth2/v2/userinfo")
	if err != nil || resp == nil {
		http.Redirect(data.Response, data.Request, "/user/login", http.StatusTemporaryRedirect)
		return
	}
	defer resp.Body.Close()

	var info struct{
		ID string `json:"id"`
		Email string `json:"email"`
		Name string `json:"name"`
	}
	json.NewDecoder(resp.Body).Decode(&info)

	username := strings.ReplaceAll(info.Name, " ", "_")
	createOrLoginUser(data, "google", info.ID, info.Email, username)
}

func handleGitHubCallback(data models.ResponseStruct) {
	token, err := githubOAuthConf.Exchange(data.Request.Context(), data.Request.URL.Query().Get("code"))
	resp, err := githubOAuthConf.Client(data.Request.Context(), token).Get("https://api.github.com/user")
	if err != nil || resp == nil {
		http.Redirect(data.Response, data.Request, "/user/login", http.StatusTemporaryRedirect)
		return
	}
	defer resp.Body.Close()

	var info struct{
		ID string `json:"id"`
		Login string `json:"login"`
		}
	json.NewDecoder(resp.Body).Decode(&info)

	emailResp, _ := githubOAuthConf.Client(data.Request.Context(), token).Get("https://api.github.com/user/emails")
	var email string
	if emailResp != nil {
    	defer emailResp.Body.Close()
    	var emails []struct {
        	Email   string `json:"email"`
        	Primary bool   `json:"primary"`
    	}
    	json.NewDecoder(emailResp.Body).Decode(&emails)
    	for _, e := range emails {
        	if e.Primary {
            	email = e.Email
            	break
        	}
    	}
}

	username := strings.ReplaceAll(info.Login, " ", "_")
	createOrLoginUser(data, "github", info.ID, email, username)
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
			log.Printf("MOCK: AddOAuth failed: %v", err)
			http.Redirect(data.Response, data.Request, "/user/login", http.StatusTemporaryRedirect)
			return
		}
		user, err = models.GetUserByOAuth(provider, oauthID)
		if err != nil {
			log.Printf("MOCK: GetUserByOAuth failed: %v", err)
			http.Redirect(data.Response, data.Request, "/user/login", http.StatusTemporaryRedirect)
			return
		}
	}
	log.Printf("MOCK: User created/found, setting session")
	session, _ := uuid.NewV4()
	user.SetUserSession(session.String())
	http.SetCookie(data.Response, &http.Cookie{
		Name:  "__Host-FRMSessionID",
		Value: session.String(),
		Path:  "/",
		HttpOnly: true,
	})
	http.Redirect(data.Response, data.Request, "/", http.StatusSeeOther)
}
