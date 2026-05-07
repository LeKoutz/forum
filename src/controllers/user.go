package controllers

import (
	"errors"
	"forum/src/ferror"
	"forum/src/models"
	"forum/src/state"
	"forum/src/utils"
	"net/http"
	"regexp"

	"github.com/gofrs/uuid"
)

func UserLogout(data state.StateController) error {
	GuestUser := models.GetGuestUser()
	cookie, err := data.GetRequest().Cookie("__Host-FRMSessionID")
	if errors.Is(err, http.ErrNoCookie) {
		return ferror.ErrorAlreadyLoggedOut
	}
	user, err := models.GetUserBySession(cookie.Value)
	if err != nil {
		return err
	}
	err = user.SetUserSession("")
	if err != nil {
		return err
	}
	http.SetCookie(*data.EditResponse(), UnsetCookie())
	data.SetUser(GuestUser)
	data.SetMessage(models.Message{Has: true, Type: "Success", Content: "Logout successful"})
	return nil
}

func AttemptLogin(data state.StateController) error {
	var email string
	var password string
	var err error
	if len(data.GetRequest().Form.Get("email")) != 0 {
		email = data.GetRequest().Form.Get("email")
	} else {
		return ferror.ErrorEmailFieldEmpty
	}
	if len(data.GetRequest().Form.Get("password")) != 0 {
		password = data.GetRequest().Form.Get("password")
	} else {
		return ferror.ErrorPasswordFieldEmpty
	}
	err = Auth(email, password)
	if err != nil {
		data.SetUser(models.GetGuestUser())
		if !errors.Is(err, ferror.ErrorWrongPassword) && !errors.Is(err, ferror.ErrorNotRegistered) {
			return ferror.ErrorInternalServerError
		}
		return err
	}
	sessionValue, err := uuid.NewV4()
	if err != nil {
		data.SetUser(models.GetGuestUser())
		return err
	}
	user, err := models.GetUserByEmail(email)
	if err != nil {
		data.SetUser(models.GetGuestUser())
		return err
	}
	data.SetUser(user).EditUser().LoggedIn = true
	err = data.EditUser().SetUserSession(sessionValue.String())
	if err != nil {
		data.SetUser(models.GetGuestUser())
		return err
	}
	http.SetCookie(*data.EditResponse(), SetCookie(data.GetUser()))
	return nil
}

func AttemptRegister(data state.StateController) error {
	var err error
	if  len(data.GetRequest().FormValue("username")) == 0 ||
		len(data.GetRequest().FormValue("email")) == 0 ||
		len(data.GetRequest().FormValue("password1")) == 0 ||
		len(data.GetRequest().FormValue("password2")) == 0 {
		return ferror.ErrorBadRequest
	}
	data.EditUser().Username = data.GetRequest().FormValue("username")
	data.EditUser().Email = data.GetRequest().FormValue("email")
	if err = data.EditUser().ValidateUser(); err != nil {
		return err
	}
	if models.IsEmailRegistered(data.GetUser().Email) {
		return ferror.ErrorEmailIsRegistered
	}
	if !models.IsUniqueUsername(data.GetUser().Username) {
		return ferror.ErrorUsernameTaken
	}
	if !CompareRegistrationPasswords(data.GetRequest().FormValue("password1"), data.GetRequest().FormValue("password2")) {
		return ferror.ErrorPasswordMismatch
	}
	password := data.GetRequest().FormValue("password1")
	if err = ValidatePasswordStrength(password); err != nil {
		return err
	}
	data.EditUser().Hash, err = utils.HashPassword(password)
	if err != nil {
		return err
	}
	if err = data.EditUser().Add(); err != nil {
		return ferror.ErrorInvalidUser
	}
	data.SetUser(models.GetGuestUser())
	data.SetMessage(models.Message{
		Content: "Registration was successful",
		Type: "Success",
		Has: true})
	return nil
}

// Strong password validation. Makes sure the password is in between 10-16
// characters and includes letters, numbers and/or punctuation symbols
func ValidatePasswordStrength(password string) error {
	unameMask := regexp.MustCompile(`^[[:punct:][:alnum:]]{10,16}$`)
	if !unameMask.MatchString(password) {
		return ferror.ErrorWeakPassword
	}
	return nil
}

func GetUserPosts(data state.StateController) error {
	posts, err := data.EditUser().GetPosts()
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

func GetUserLikedPosts(data state.StateController) error {
	var err error
	var posts models.Posts
	posts, err = data.EditUser().GetLikedPosts()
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

func GetUserActivity(data state.StateController) error {
	return data.EditUser().GetActivity()
}
