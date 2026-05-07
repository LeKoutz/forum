package handlers

import (
	"forum/src/controllers"
	"forum/src/state"
	"forum/src/views"
	"net/http"
)

func MarkAllNotificationsAsRead(data state.StateHandler) {
	err := controllers.MarkAllNotificationsAsRead(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	previousURL := data.GetRequest().Referer()
	if previousURL == "" {
		previousURL = "/"
	}
	http.Redirect(*data.EditResponse(), data.GetRequest(), previousURL, http.StatusSeeOther)
}
