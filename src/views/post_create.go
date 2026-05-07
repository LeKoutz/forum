package views

import (
	"forum/src/state"
)

func PostCreate(data state.StateView) {
	data.SetView("post_create_view").WriteResponse()
}
