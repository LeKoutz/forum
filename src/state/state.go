package state

import (
	"forum/src/ferror"
	"forum/src/models"
	"forum/src/utils"
	"html/template"
	"net/http"
)

var (
	templatesDir = "templates"
	tmpl         *template.Template
)

type State struct {
	WebsiteName   string
	View          string
	User          models.User
	Posts         models.Posts
	Categories    models.Categories
	EditingPost   bool
	EditCommentId int64
	Error         ferror.Error
	Request       *http.Request
	Response      http.ResponseWriter
	Redirect      string
	Message       models.Message
	Version       string
}

type StateView interface {
	SetView(string) *State
	WriteResponse()
}

type StateController interface {
	// FormValue(string) string

	EditCategories() *models.Categories
	GetCategories() models.Categories
	SetCategories(models.Categories) *State

	EditCategory() *models.Category
	GetCategory() models.Category
	SetCategory(models.Category) *State

	EditPost() *models.Post
	GetPost() models.Post
	SetPost(models.Post) *State
	SetEditPost(bool)

	SetPosts(models.Posts) *State

	EditComment() *models.Comment
	GetComment() models.Comment
	SetEditCommentId(int64)

	GetUser() models.User
	SetUser(models.User) *State
	EditUser() *models.User

	GetRequest() *http.Request
	EditResponse() *http.ResponseWriter

	SetRedirect(string) *State

	SetMessage(models.Message) *State
	SetView(string) *State
	SetErrorConsume(error) *State
	WriteResponse()
}

type StateHandler interface {
	Init() *State
	SetErrorConsume(error) *State
	GetError() *ferror.Error

	GetUser() models.User
	EditUser() *models.User
	SetCategories(models.Categories) *State

	GetRequest() *http.Request
	EditResponse() *http.ResponseWriter

	GetRedirect() string

	ReturnController() StateController
	ReturnView() StateView
}

type StateRoute interface {
	Init() *State
	SetErrorConsume(error) *State
	GetError() *ferror.Error
	SetResponse(res http.ResponseWriter) *State

	GetRequest() *http.Request
	SetRequest(req *http.Request) *State

	SetView(string) *State

	GetUser() models.User
	SetUser(models.User) *State
	EditUser() *models.User

	WriteResponse()

	ReturnHandler() StateHandler
}

func (r State) EditResponse() *http.ResponseWriter {
	return &r.Response
}

func (r State) GetRedirect() string {
	return r.Redirect
}

func (r *State) SetMessage(m models.Message) *State {
	r.Message = m
	return r
}

func (r *State) SetRedirect(s string) *State {
	r.Redirect = s
	return r
}
func (r *State) ReturnController() StateController {
	return r
}

func (r *State) ReturnView() StateView {
	return r
}

func (r *State) ReturnHandler() StateHandler {
	return r
}

func (r *State) GetError() *ferror.Error {
	return &r.Error
}

func (r State) GetRequest() *http.Request {
	return r.Request
}

func (r State) WriteResponse() {
	if r.Error.StatusCode != 0 {
		r.Response.WriteHeader(r.Error.StatusCode)
	}
	respondView(r)
}

func (r *State) Init() *State {
	r.WebsiteName = "Forum"
	r.InitUser()
	r.Version = utils.GetVersion()
	return r
}

func (r *State) SetWebsiteName(websiteName string) *State {
	r.WebsiteName = websiteName
	return r
}

func (r *State) SetView(viewname string) *State {
	r.View = viewname
	return r
}

func (r *State) SetError(err ferror.Error) *State {
	r.Error = err
	return r
}

func (r *State) SetErrorConsume(err error) *State {
	r.Error.Consume(err)
	r.Error.LogError()
	return r
}

func (r *State) SetRequest(req *http.Request) *State {
	r.Request = req
	return r
}

func (r *State) SetResponse(res http.ResponseWriter) *State {
	r.Response = res
	return r
}

func (r *State) GetResponse(res http.ResponseWriter) http.ResponseWriter {
	return r.Response
}

func InitTemplates() error {
	var err error
	tmpl, err = template.ParseGlob(templatesDir + "/*.html")
	return err
}

func respondView(data State) {
	err := tmpl.ExecuteTemplate(data.Response, data.View, data)
	if err != nil {
		data.Error.Consume(err)
		data.SetView("error_view").WriteResponse()
		return
	}
}
