package db

import (
	"errors"
	"forum/src/ferror"
	"forum/src/utils"

	"github.com/mattn/go-sqlite3"
)

type CategoryRow struct{Id int64; Name string; Description string}

func GetCategoryById(id int64) (CategoryRow, error) {
	var err error
	var cr CategoryRow
	stmt, err := db.Prepare(`SELECT name, description FROM categories WHERE id = ?`)
	if err != nil {
		return cr, err
	}
	_, err = stmt.Exec(cr.Name, cr.Description)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return cr, err
	}
	return cr, err
}

func AddCategory(cr CategoryRow) error {
	var err error
	stmt, err := db.Prepare("INSERT INTO categories (name, description) VALUES (?, ?)")
	if err != nil {
		return err
	}
	_, err = stmt.Exec(cr.Name, cr.Description)
	if err != nil {
		if sqliteErr, ok := err.(sqlite3.Error); ok {
			if sqliteErr.Code == sqlite3.ErrConstraint && sqliteErr.ExtendedCode == sqlite3.ErrConstraintUnique {
				return ferror.ErrorCategoryAlreadyExists
			}
		}
	}
	return err
}
