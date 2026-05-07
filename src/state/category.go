package state

import "forum/src/models"

func (r *State) InitCategory() {
	var category models.Category
	r.Categories = models.Categories{category}
}

func (r *State) EditCategory() *models.Category {
	if r.Categories == nil {
		r.InitCategory()
	}
	return &r.Categories[0]
}

func (r *State) GetCategory() models.Category {
	return *r.EditCategory()
}

func (r *State) SetCategory(category models.Category) *State {
	r.Categories = models.Categories{category}
	return r
}
