package db

import (
	"errors"
	"forum/src/utils"
)

type CategoriesRows []struct{Id int64; Name string; Description string}

func GetAllCategories() (CategoriesRows, error) {
	rows, err := db.Query(`SELECT id, name, description FROM categories`)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return nil, err
	}
	defer rows.Close()
	var categories CategoriesRows
	for rows.Next() {
		var category CategoryRow
		err = rows.Scan(&category.Id, &category.Name, &category.Description)
		if err != nil {
			err = errors.Join(utils.GetFunctionName(), err)
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}

func GetCategoriesByPostId(post_id int64) (CategoriesRows, error) {
	var categories CategoriesRows
	var err error
	rows, err := db.Query(`
	SELECT c.id, c.name, c.description
	FROM categories c
	JOIN posts_categories pc ON c.id = pc.category_id
	WHERE pc.post_id = ?
	`, post_id)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return categories, err
	}
	defer rows.Close()
	for rows.Next() {
		var category CategoryRow
		err = rows.Scan(&category.Id, &category.Name, &category.Description)
		if err != nil {
			err = errors.Join(utils.GetFunctionName(), err)
			return categories, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}
