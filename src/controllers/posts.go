package controllers

import (
	"forum/src/ferror"
	"forum/src/models"
	"forum/src/state"
	"forum/src/utils"
	"strings"
)

func ParsePostId(data state.StateController) (int64, error) {
	var postIdStr string
	var postId int64
	var ok bool
	var err error
	postIdStr = data.GetRequest().FormValue("post-id")
	if len(postIdStr) != 0 {
		goto Convert
	}
	postIdStr, ok = strings.CutPrefix(data.GetRequest().RequestURI, "/post/edit/")
	if ok && len(postIdStr) != 0 {
		goto Convert
	}
	postIdStr, ok = strings.CutPrefix(data.GetRequest().RequestURI, "/post/view/")
	if ok && len(postIdStr) != 0 {
		goto Convert
	}
	if len(postIdStr) == 0 {
		return 0, ferror.ErrorPostEmptyId
	}
Convert:
	postId, err = utils.StringToInt64(postIdStr)
	if err != nil || postId == 0 {
		return 0, ferror.ErrorInvalidPostId
	}
	return postId, nil
}

func markSelectedCategories(categories models.Categories, selected models.Categories) models.Categories {
	selectedIDs := make(map[int64]bool, len(selected))
	for _, category := range selected {
		selectedIDs[category.Id] = true
	}
	for i := range categories {
		categories[i].Selected = selectedIDs[categories[i].Id]
	}
	return categories
}

func getPostDataById(data state.StateController) error {
	var err error
	err = data.EditPost().GetById()
	if err != nil {
		if err == ferror.ErrorNoRows {
			return ferror.ErrorContentNotFound
		}
		return err
	}
	data.EditPost().Comments, err = data.EditPost().GetComments()
	if err != nil {
		if err == ferror.ErrorNoRows {
			return ferror.ErrorContentNotFound
		}
		return err
	}
	for i := range data.GetPost().Comments {
		err = data.EditPost().Comments[i].GetReactions()
		if err != nil {
			return err
		}
		err = data.EditPost().Comments[i].GetReactionsByUserId(data.GetUser().Id)
		if err != nil {
			return err
		}
	}
	err = data.EditPost().GetCategories()
	if err != nil {
		return err
	}
	err = data.EditPost().GetReactions()
	if err != nil {
		return err
	}
	err = data.EditPost().GetReactionsByUserId(data.GetUser().Id)
	if err != nil {
		return err
	}
	return nil
}

func ShowPosts(data state.StateController) error {
	var err error
	data.EditPost().Id, err = ParsePostId(data)
	if err != nil {
		return err
	}
	posts, err := models.GetAllPosts()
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
