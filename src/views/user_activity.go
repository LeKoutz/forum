package views

import "forum/src/state"

func UserActivity(data state.StateView) {
	data.SetView("user_activities").WriteResponse()
}
