package handlers

import (
	"forum/src/controllers"
	"forum/src/state"
	"forum/src/views"
)

func ShowPosts(data state.StateHandler) {
	err := controllers.ShowPosts(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.PostsView(data.ReturnView())
}
