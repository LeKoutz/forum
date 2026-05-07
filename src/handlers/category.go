package handlers

import (
	"forum/src/controllers"
	"forum/src/state"
	"forum/src/views"
)

func ShowCategory(data state.StateHandler) {
	var err error
	err = controllers.ShowCategory(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.Category(data.ReturnView())
}
