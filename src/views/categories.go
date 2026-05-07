package views

import "forum/src/state"

func Categories(data state.StateView) {
	data.SetView("categories_view").WriteResponse()
}
