package handlers

import (
	"forum/src/controllers"
	"forum/src/state"
	"forum/src/views"
)

func ShowCategories(data state.StateHandler) {
	controllers.ShowCategories(data.ReturnController())
	views.Categories(data.ReturnView())
}
