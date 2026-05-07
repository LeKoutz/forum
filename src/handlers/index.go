package handlers

import (
	"forum/src/controllers"
	"forum/src/state"
	"forum/src/views"
)

func Index(data state.StateHandler) {
	err := controllers.Index(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.Index(data.ReturnView())
}
