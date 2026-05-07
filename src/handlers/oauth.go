package handlers

import (
	"forum/src/controllers"
	"forum/src/ferror"
	"forum/src/state"
	"forum/src/views"
)

func HandleOAuthLoginGoogle(data state.StateHandler) {
	controllers.HandleOAuthLogin(data.ReturnController(), "google")
}

func HandleOAuthLoginGithub(data state.StateHandler) {
	controllers.HandleOAuthLogin(data.ReturnController(), "github")
}

func HandleGoogleCallback(data state.StateHandler) {
	cookieState, err := data.GetRequest().Cookie("__Host-FRMState")
	if err != nil {
		data.SetErrorConsume(ferror.ErrorCookieNotFound)
		views.ErrorView(data.ReturnView())
		return
	}
	urlState := data.GetRequest().URL.Query().Get("state")
	if cookieState.Value != urlState {
		data.SetErrorConsume(ferror.ErrorInvalidOAuthState)
		views.ErrorView(data.ReturnView())
		return
	}
	err = controllers.OAuthGoogleCallback(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.Index(data.ReturnView())
}

func HandleGitHubCallback(data state.StateHandler) {
	cookieState, err := data.GetRequest().Cookie("__Host-FRMState")
	if err != nil {
		data.SetErrorConsume(ferror.ErrorCookieNotFound)
		views.ErrorView(data.ReturnView())
		return
	}
	urlState := data.GetRequest().URL.Query().Get("state")
	if cookieState.Value != urlState {
		data.SetErrorConsume(ferror.ErrorInvalidOAuthState)
		views.ErrorView(data.ReturnView())
		return
	}
	err = controllers.OAuthGitHubCallback(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.Index(data.ReturnView())
}
