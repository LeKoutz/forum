package controllers

import (
	"fmt"
	"forum/src/ferror"
	"forum/src/models"
	"forum/src/state"
)

func ShowPost(data state.StateController) error {
	var err error
	data.EditPost().Id, err = ParsePostId(data)
	if err != nil {
		return err
	}
	err = getPostDataById(data)
	if err != nil {
		return err
	}
	return data.EditUser().MarkAsReadPost(data.GetPost())
}

func CreatePost(data state.StateController) error {
	err := ParseCreatePostRequest(data)
	if err != nil {
		return err
	}
	_, err = data.EditPost().Add()
	data.SetRedirect(fmt.Sprintf("/post/view/%d", data.GetPost().Id))
	return err
}

func ShowEditPost(data state.StateController) error {
	var err error
	err = commonPostEditPrework(data)
	if err != nil {
		return err
	}
	categories := data.GetCategories()
	err = data.EditPost().GetCategories()
	if err != nil {
		return err
	}
	data.SetCategories(markSelectedCategories(categories, data.GetPost().Categories))
	data.SetEditPost(true)
	return nil
}


func ParseCreatePostRequest(data state.StateController) error {
	var categories models.Categories
	data.EditPost().UserId = data.EditUser().Id
	data.EditPost().Title = data.GetRequest().FormValue("title")
	data.EditPost().Body = data.GetRequest().FormValue("body")
	err := categories.GetAll()
	if err != nil {
		return err
	}
	for _, category := range categories {
		cc := fmt.Sprintf("category-%d", category.Id)
		if data.GetRequest().FormValue(cc) == "on" {
			data.EditPost().Categories = append(data.EditPost().Categories, category)
		}
	}
	imageFile, _, err := data.GetRequest().FormFile("image")
	if err == nil {
		defer imageFile.Close()
		data.EditPost().ImagePath, err = models.SaveImage(imageFile)
		if err != nil {
			return err
		}
	}
	return nil
}

func commonPostEditPrework(data state.StateController) error {
	var err error
	data.EditPost().Id, err = ParsePostId(data)
	if err != nil {
		return err
	}
	err = data.EditPost().GetById()
	if err != nil {
		return err
	}
	err = data.EditCategories().GetAll()
	if err != nil {
		return err
	}
	return verifyUserPostAssociation(data)
}

func verifyUserPostAssociation(data state.StateController) error {
	// Check your priviledge
	if data.GetPost().UserId != data.GetUser().Id {
		return ferror.ErrorCommentPermissionDenied
	}
	return nil
}

func UpdatePost(data state.StateController) error {
	var err error
	err = commonPostEditPrework(data)
	if err != nil {
		return err
	}
	post_image_path := data.GetPost().ImagePath
	err = data.GetRequest().ParseMultipartForm(models.MaxImageSize)
	if err != nil {
		return err
	}
	err = ParseCreatePostRequest(data)
	if err != nil {
		return err
	}
	if data.GetPost().ImagePath == "" {
		data.EditPost().ImagePath = post_image_path
	}
	err = data.EditPost().Update()
	if err != nil {
		return err
	}
	data.SetEditPost(false)
	data.SetRedirect(fmt.Sprintf("/post/view/%d", data.GetPost().Id))
	return nil
}

func LikePost(data state.StateController) error {
	var err error
	err = data.EditUser().LikePost(data.GetPost().Id)
	if err != nil {
		return err
	}
	data.SetRedirect(fmt.Sprintf("/post/view/%d", data.GetPost().Id))
	return data.EditPost().CreateReactionNotification(data.GetUser().Id, "like")
}

func DislikePost(data state.StateController) error {
	var err error
	err = data.EditUser().DislikePost(data.GetPost().Id)
	if err != nil {
		return err
	}
	data.SetRedirect(fmt.Sprintf("/post/view/%d", data.GetPost().Id))
	return data.EditPost().CreateReactionNotification(data.GetUser().Id, "dislike")
}

func PostReaction(data state.StateController) error {
	var post models.Post
	var err error
	post.Id, err = ParsePostId(data)
	if err != nil {
		return ferror.ErrorInvalidPostId
	}
	err = post.GetById()
	if err != nil {
		return err
	}
	switch data.GetRequest().FormValue("action") {
	case "like":
		return LikePost(data)
	case "dislike":
		return DislikePost(data)
	default:
		return ferror.ErrorUnknownAction
	}
}
