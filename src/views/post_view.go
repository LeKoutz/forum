package views

import "forum/src/state"

func PostView(data state.StateView) {
	data.SetView("post_view").WriteResponse()
}
