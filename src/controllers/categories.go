package controllers

import (
	"forum/src/ferror"
	"forum/src/models"
	"forum/src/state"
	"forum/src/utils"
	"strings"
)

func ParseCategoryId(data state.StateController) (int64, error) {
	id, ok := strings.CutPrefix(data.GetRequest().RequestURI, "/category/view/")
	if !ok || len(id) == 0 {
		return 0, ferror.ErrorCategoryEmptyId
	}
	categoryId, err := utils.StringToInt64(id)
	if err != nil {
		return 0, ferror.ErrorInvalidCategoryId
	}
	return categoryId, nil
}

func ShowCategories(data state.StateController) error {
	err := data.EditCategories().GetAll()
	if err != nil {
		return err
	}
	return nil
}

func ShowCategory(data state.StateController) error {
	var err error
	data.EditCategory().Id, err = ParseCategoryId(data)
	if err != nil {
		return err
	}
	err = data.EditCategory().GetCategoryById()
	if err != nil {
		return err
	}
	posts, err := models.GetPostsByCategoryId(data.GetCategory().Id)
	if err != nil {
		return err
	}
	for i := range posts {
		err = posts[i].GetReactions()
		if err != nil {
			return err
		}
		err = posts[i].GetReactionsByUserId(data.GetUser().Id)
		if err != nil {
			return err
		}
	}
	data.SetPosts(posts)
	return nil
}
