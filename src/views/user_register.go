package views

import (
	"forum/src/state"
)

func UserRegister(data state.StateView) {
	data.SetView("user_register_view").WriteResponse()
}
