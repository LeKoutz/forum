package views

import "forum/src/state"

func UserView(data state.StateView) {
	data.SetView("user_view").WriteResponse()
}
