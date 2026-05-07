package models

import (
	"errors"
	"forum/src/ferror"
	"forum/src/utils"

	"github.com/mattn/go-sqlite3"
)

type Category struct {
	Id          int64
	Name        string
	Description string
	Selected    bool
}

func (c *Category) IsEmpty() bool {
	return c == nil || *c == Category{}
}

func (category *Category) GetCategoryById() error {
	err := db.QueryRow(`SELECT name, description FROM categories WHERE id = ?`, category.Id).Scan(&category.Name, &category.Description)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	return nil
}

func (c *Category) ValidateCategory() error {
	if len(c.Name) == 0 {
		return ferror.ErrorCategoryNameEmpty
	}
	if len(c.Name) >= 128 {
		return ferror.ErrorCategoryNameTooLong
	}
	return nil
}

func (c *Category) Add() error {
	return addCategory(*c)
}

func addCategory(category Category) error {
	err := category.ValidateCategory()
	if err != nil {
		return err
	}
	stmt, err := db.Prepare("INSERT INTO categories (name, description) VALUES (?, ?)")
	if err != nil {
		return err
	}
	_, err = stmt.Exec(category.Name, category.Description)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok {
			if sqliteErr.Code == sqlite3.ErrConstraint && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
				return ferror.ErrorCategoryAlreadyExists
			}
		}
	}
	return err
}
