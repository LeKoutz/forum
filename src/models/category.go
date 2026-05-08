package models

import (
	"forum/src/db"
	"forum/src/ferror"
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
	var err error
	err = c.ValidateCategory()
	if err != nil {
		return err
	}
	return db.AddCategory(db.CategoryRow{
		Name: c.Name,
		Description: c.Description,
	})
}
