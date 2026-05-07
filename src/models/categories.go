package models

import (
	"errors"
	"forum/src/utils"
)

type Categories []Category

func (c *Categories) GetAll() error {
	var err error
	*c, err = getAllCategories()
	return err
}

func getAllCategories() (Categories, error) {
	rows, err := db.Query(`SELECT id, name, description FROM categories`)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return nil, err
	}
	defer rows.Close()
	var categories Categories
	for rows.Next() {
		var category Category
		err = rows.Scan(&category.Id, &category.Name, &category.Description)
		if err != nil {
			err = errors.Join(utils.GetFunctionName(), err)
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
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
	p.Categories, err = getCategoriesByPostId(p.Id)
	return err
}

func getCategoriesByPostId(post_id int64) (Categories, error) {
	var categories Categories
	rows, err := db.Query(`
	SELECT c.id, c.name, c.description
	FROM categories c
	JOIN posts_categories pc ON c.id = pc.category_id
	WHERE pc.post_id = ?
	`, post_id)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return Categories{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var category Category
		err = rows.Scan(&category.Id, &category.Name, &category.Description)
		if err != nil {
			err = errors.Join(utils.GetFunctionName(), err)
			return []Category{}, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}
