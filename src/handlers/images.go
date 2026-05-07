package handlers

import (
	"forum/src/controllers"
	"forum/src/ferror"
	"forum/src/state"
	"forum/src/views"
	"net/http"
)

func HandleImages(data state.StateHandler) {
	imgURL, err := controllers.HandleImages(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(ferror.ErrorNotFound)
		views.ErrorView(data.ReturnView())
		return
	}
	http.ServeFile(*data.EditResponse(), data.GetRequest(), "./uploads/images/"+imgURL)
}
