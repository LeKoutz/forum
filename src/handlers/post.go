package handlers

import (
	"forum/src/controllers"
	"forum/src/ferror"
	"forum/src/models"
	"forum/src/state"
	"forum/src/utils"
	"forum/src/views"
	"net/http"
)

func ShowPost(data state.StateHandler) {
	var err error
	err = controllers.ShowPost(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.PostView(data.ReturnView())
}

func handlerPostCreateGet(data state.StateHandler) {
	err := (data.ReturnController()).EditCategories().GetAll()
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	views.PostCreate(data.ReturnView())
}

func handlerPostCreatePost(data state.StateHandler) {
	var err error
	err = data.GetRequest().ParseMultipartForm(models.MaxImageSize)
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	err = controllers.CreatePost(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	http.Redirect(*data.EditResponse(), data.GetRequest(), data.GetRedirect(), http.StatusSeeOther)
}

func HandlePostCreate(data state.StateHandler) {
	switch data.GetRequest().Method {
	case http.MethodGet:
		handlerPostCreateGet(data)
		return
	case http.MethodPost:
		handlerPostCreatePost(data)
		return
	default:
		data.SetErrorConsume(ferror.ErrorMethodNotAllowed)
		views.ErrorView(data.ReturnView())
		return
	}
}


func HandlePostEdit(data state.StateHandler) {
	var err error
	switch data.GetRequest().Method {
	case http.MethodGet:
		err = controllers.ShowEditPost(data.ReturnController())
		if err != nil {
			data.SetErrorConsume(err)
			views.ErrorView(data.ReturnView())
			return
		}
		views.PostCreate(data.ReturnView())
		return
	case http.MethodPost:
		err = controllers.UpdatePost(data.ReturnController())
		if err != nil {
			data.SetErrorConsume(err)
			views.ErrorView(data.ReturnView())
			return
		}
		utils.LogDebug(data)
		http.Redirect(*data.EditResponse(), data.GetRequest(), data.GetRedirect(), http.StatusSeeOther)
		return
	default:
		data.SetErrorConsume(ferror.ErrorMethodNotAllowed)
		views.ErrorView(data.ReturnView())
	}
}

func HandlePostReaction(data state.StateHandler) {
	var err error
	err = controllers.PostReaction(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	http.Redirect(*data.EditResponse(), data.GetRequest(), data.GetRedirect(), http.StatusSeeOther)
}

func HandlePostDelete(data state.StateHandler) {
	var err error
	var post models.Post
	post.Id, err = controllers.ParsePostId(data.ReturnController())
	if err != nil {
		data.SetErrorConsume(ferror.ErrorInvalidPostId)
		views.ErrorView(data.ReturnView())
		return
	}
	err = post.GetById()
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	if post.UserId != data.GetUser().Id {
		data.SetErrorConsume(ferror.ErrorPostPermissionDenied)
		views.ErrorView(data.ReturnView())
		return
	}
	err = post.Delete()
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data.ReturnView())
		return
	}
	http.Redirect(*data.EditResponse(), data.GetRequest(), data.GetRedirect(), http.StatusSeeOther)
}
