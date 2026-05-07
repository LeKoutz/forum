package views

import "forum/src/state"

func Category(data state.StateView) {
	data.SetView("category_view").WriteResponse()
}
