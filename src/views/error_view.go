package views

import (
	"forum/src/state"
)

func ErrorView(data state.StateView) {
	data.SetView("error_view").WriteResponse()
}
