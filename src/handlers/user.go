package handlers

import (
	"forum/src/controllers"
	"forum/src/ferror"
	"forum/src/state"
	"forum/src/views"
	"net/http"
)

func UserLogin(data state.StateHandler) {
	if data.GetUser().LoggedIn {
		data.SetErrorConsume(ferror.ErrorAlreadyLoggedIn)	
		views.Index(data.ReturnView())
		return
	}
	switch data.GetRequest().Method {
	case http.MethodPost:
		controllers.AttemptLogin(data.ReturnController())
		http.Redirect(*data.EditResponse(), data.GetRequest(), "/", http.StatusSeeOther)
	case http.MethodGet:
		views.UserLogin(data.ReturnController())
	default:
		data.SetErrorConsume(ferror.ErrorMethodNotAllowed)
		views.ErrorView(data.ReturnView())
	}
}

func UserLogout(data state.StateHandler) {
	var err error
	err = controllers.UserLogout(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.UserLogout(data.ReturnController())
}

func ShowUserPosts(data state.StateHandler) {
	var err error
	err = controllers.GetUserLikedPosts(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.PostsView(data.ReturnView())
}

func ShowUserLikedPosts(data state.StateHandler) {
	var err error
	err = controllers.GetUserLikedPosts(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.PostsView(data.ReturnView())
}

func ShowUserView(data state.StateHandler) {
	views.UserView(data.ReturnView())
}

func ShowUserActivity(data state.StateHandler) {
	err := controllers.GetUserActivity(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(ferror.ErrorInternalServerError)
		views.UserActivity(data.ReturnView())
		return
	}
	views.UserActivity(data.ReturnView())
}

func UserRegister(data state.StateHandler) {
	if data.GetUser().LoggedIn {
		data.SetErrorConsume(ferror.ErrorAlreadyLoggedIn)
		views.Index(data.ReturnView())
		return
	}
	switch data.GetRequest().Method {
	case http.MethodGet:
		views.UserRegister(data.ReturnView())
		return
	case http.MethodPost:
		controllers.AttemptRegister(data.ReturnController())
		return
	default:
		data.SetErrorConsume(ferror.ErrorMethodNotAllowed)
		views.UserActivity(data.ReturnView())
	}
}
