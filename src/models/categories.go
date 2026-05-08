package models

import (
	"forum/src/db"
)

type Categories []Category

func (categories *Categories) GetAll() error {
	var err error
	var categories_rows db.CategoriesRows
	categories_rows, err = db.GetAllCategories()
	for _, item := range categories_rows {
		category := Category{
			Id: item.Id,
			Name: item.Name,
			Description: item.Description,
		}
		*categories = append(*categories, category)
	}
	return err
}

func (c *Categories) IsEmpty() bool {
	if c == nil {
		return true
	}
	if c == (&Categories{}) {
		return true
	}
	return false
}

func (p *Post) GetCategories() error {
	var err error
	var categories_rows db.CategoriesRows
	categories_rows, err = db.GetCategoriesByPostId(p.Id)
	for _, item := range categories_rows {
		category := Category{
			Id: item.Id,
			Name: item.Name,
			Description: item.Description,
		}
		p.Categories = append(p.Categories, category)
	}
	return err
}
