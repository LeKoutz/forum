package views

import (
	"forum/src/state"
)

func UserLogin(data state.StateView) {
	data.SetView("user_login_view").WriteResponse()
}
