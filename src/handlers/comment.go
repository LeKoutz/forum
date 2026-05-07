package handlers

import (
	"forum/src/controllers"
	"forum/src/state"
	"forum/src/views"
	"net/http"
)

func HandleCommentCreate(data state.StateHandler) {
	var err error
	err = controllers.CommentCreate(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	http.Redirect(*data.EditResponse(), data.GetRequest(), data.GetRedirect(), http.StatusSeeOther)
}

func HandleCommentReaction(data state.StateHandler) {
	var err error
	err = controllers.CommentReaction(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	http.Redirect(*data.EditResponse(), data.GetRequest(), data.GetRedirect(), http.StatusSeeOther)
}

func HandleCommentDelete(data state.StateHandler) {
	var err error
	err = controllers.CommentDelete(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	http.Redirect(*data.EditResponse(), data.GetRequest(), data.GetRedirect(), http.StatusSeeOther)
}

func HandleCommentEdit(data state.StateHandler) {
	var err error
	err = controllers.CommentEdit(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.PostView(data.ReturnView())
}
