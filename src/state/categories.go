package state

import "forum/src/models"

func (r *State) EditCategories() *models.Categories {
	return &r.Categories
}

func (r *State) GetCategories() models.Categories {
	return r.Categories
}

func (r *State) SetCategories(categories models.Categories) *State {
	r.Categories = categories
	return r
}
