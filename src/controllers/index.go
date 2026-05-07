package controllers

import "forum/src/state"

func Index(data state.StateController) error {
	return data.EditCategories().GetAll()
}
