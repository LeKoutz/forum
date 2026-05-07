package views

import "forum/src/state"

func PostsView(data state.StateView) {
	data.SetView("posts_view").WriteResponse()
}
