package state

import "forum/src/models"

func (r *State) InitUser() *State {
	r.User = models.GetGuestUser()
	return r
}

func (r *State) EditUser() *models.User {
	return &r.User
}

func (r State) GetUser() models.User {
	return r.User
}

func (r *State) SetUser(user models.User) *State {
	r.User = user
	return r
}
