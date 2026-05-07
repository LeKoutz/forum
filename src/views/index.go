package views

import (
	"forum/src/state"
)

func Index(data state.StateView) {
	data.SetView("index_view").WriteResponse()
}
