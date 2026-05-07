package router

import (
	"forum/src/ferror"
	"forum/src/handlers"
	"forum/src/models"
	"forum/src/state"
	"forum/src/views"
	"log"
	"net/http"
	"strings"
)

type Routes []Route

type RouteController func(state.StateHandler)

type Route struct {
	Function   RouteController
	Prefix     bool
	Method     string
	Path       string
	NeedsLogin bool
}

var routes = Routes{
	Route{Method: "GET", Path: "/", Function: handlers.Index},

	Route{Method: "GET", Path: "/category/view/", Prefix: true, Function: handlers.ShowCategory},
	Route{Method: "GET", Path: "/categories", Prefix: true, Function: handlers.ShowCategories},

	Route{Method: "POST", Path: "/comment/create", Function: handlers.HandleCommentCreate, NeedsLogin: true},
	Route{Method: "POST", Path: "/comment/react", Function: handlers.HandleCommentReaction},
	Route{Method: "POST", Path: "/comment/edit", Function: handlers.HandleCommentEdit, NeedsLogin: true},
	Route{Method: "POST", Path: "/comment/delete", Function: handlers.HandleCommentDelete, NeedsLogin: true},

	Route{Method: "GET", Path: "/auth/google/callback", Prefix: true, Function: handlers.HandleGoogleCallback},
	Route{Method: "GET", Path: "/auth/google", Prefix: true, Function: handlers.HandleOAuthLoginGoogle},
	Route{Method: "GET", Path: "/auth/github/callback", Prefix: true, Function: handlers.HandleGitHubCallback},
	Route{Method: "GET", Path: "/auth/github", Prefix: true, Function: handlers.HandleOAuthLoginGithub},

	Route{Method: "GET", Path: "/posts", Function: handlers.ShowPosts},
	Route{Method: "*", Path: "/post/create", Function: handlers.HandlePostCreate, NeedsLogin: true},
	Route{Method: "POST", Path: "/post/react", Function: handlers.HandlePostReaction, NeedsLogin: true},
	Route{Method: "GET", Path: "/post/view/", Prefix: true, Function: handlers.ShowPost},
	Route{Method: "GET", Path: "/post/comment", Function: handlers.ShowPost},
	Route{Method: "*", Path: "/post/edit", Prefix: true, Function: handlers.HandlePostEdit, NeedsLogin: true},
	Route{Method: "POST", Path: "/post/delete", Function: handlers.HandlePostDelete, NeedsLogin: true},

	Route{Method: "*", Path: "/user/login", Function: handlers.UserLogin},
	Route{Method: "*", Path: "/user/register", Function: handlers.UserRegister},
	Route{Method: "GET", Path: "/user/logout", Function: handlers.UserLogout, NeedsLogin: true},
	Route{Method: "GET", Path: "/user/posts", Function: handlers.ShowUserPosts, NeedsLogin: true},
	Route{Method: "GET", Path: "/user/likes", Function: handlers.ShowUserLikedPosts, NeedsLogin: true},
	Route{Method: "POST", Path: "/user/notifications", Function: handlers.MarkAllNotificationsAsRead, NeedsLogin: true},
	Route{Method: "GET", Path: "/user", Function: handlers.ShowUserView, NeedsLogin: true},
	Route{Method: "GET", Path: "/user/activity", Function: handlers.ShowUserActivity, NeedsLogin: true},

	Route{Method: "GET", Path: "/uploads/", Prefix: true, Function: handlers.HandleImages},
}

func matchRoute(data state.StateRoute) (*Route, error) {
	for _, route_s := range routes {
		if route_s.Prefix && strings.HasPrefix(data.GetRequest().RequestURI, route_s.Path) {
			if route_s.Method == data.GetRequest().Method || route_s.Method == "*" {
				return &route_s, nil
			} else {
				return nil, ferror.ErrorMethodNotAllowed
			}
		} else if strings.Compare(data.GetRequest().RequestURI, route_s.Path) == 0 {
			if route_s.Method == data.GetRequest().Method || route_s.Method == "*" {
				return &route_s, nil
			} else {
				return nil, ferror.ErrorMethodNotAllowed
			}
		}
	}
	return nil, ferror.ErrorNotFound
}

func RouteToController(data state.StateRoute) {
	route, err := matchRoute(data)
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(data)
		return
	}
	if route != nil {
		if data.GetUser().LoggedIn && route.NeedsLogin {
			route.Function(data.(state.StateHandler))
		} else if !route.NeedsLogin {
			route.Function(data.(state.StateHandler))
		} else {
			data.SetErrorConsume(ferror.ErrorUnauthorizedAction)
			views.ErrorView(data)
		}
		return
	}
	data.SetErrorConsume(ferror.ErrorNotFound)
	views.ErrorView(data)
}

func RoutesHandler(res http.ResponseWriter, req *http.Request) {
	log.Printf("Info: %s -> %s http://%s%s", req.RemoteAddr, req.Method, req.Host, req.RequestURI)
	log.Printf("Cookies: %d", len(req.Cookies()))
	var err error
	data := state.State{}
	data.Init().SetResponse(res).SetRequest(req).SetUser(models.GetGuestUser())
	for _, cookie := range req.Cookies() {
		if cookie.Name == "__Host-FRMSessionID" {
			user, err := models.GetUserBySession(cookie.Value)
			if err != nil {
				data.SetErrorConsume(err)
				// data.GetError().LogError()
				break
			}
			data.SetUser(user)
			data.EditUser().LoggedIn = true
			err = data.EditUser().GetNotifications()
			if err != nil {
				data.SetErrorConsume(err)
				// data.GetError().LogError()
			}
		}
	}

	err = data.Request.ParseForm()
	if err != nil {
		data.SetErrorConsume(err)
		views.ErrorView(&data)
		return
	}
	// utils.LogDebug(data.Request.Form)
	if req.Method != http.MethodPost && req.Method != http.MethodGet {
		data.SetErrorConsume(ferror.ErrorMethodNotAllowed)
		views.ErrorView(&data)
		return
	}
	RouteToController(&data)
}
