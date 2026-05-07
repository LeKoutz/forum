package views

import (
	"forum/src/state"
)

func UserLogout(data state.StateView) {
	data.SetView("user_logout_view").WriteResponse()
}
