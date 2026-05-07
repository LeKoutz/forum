package state

import "forum/src/models"

func (r *State) SetEditPost(b bool) {
	r.EditingPost = b
}

func (r *State) InitPost() {
	var post models.Post
	r.Posts = models.Posts{post}
}

func (r *State) EditPost() *models.Post {
	if r.Posts == nil {
		r.InitPost()
	}
	return &r.Posts[0]
}

func (r *State) GetPost() models.Post {
	return *r.EditPost()
}

func (r *State) SetPost(post models.Post) *State {
	r.Posts = models.Posts{post}
	return r
}
