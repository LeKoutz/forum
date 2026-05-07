package state

import "forum/src/models"

func (r *State) InitComment() {
	var comment models.Comment
	if r.Posts == nil {
		r.InitPost()
	}
	r.EditPost().Comments = models.Comments{comment}
}

func (r *State) SetComment(comment models.Comment) {
	r.EditPost().Comments = models.Comments{comment}
}

func (r *State) GetComment() models.Comment {
	return *r.EditComment()
}

func (r *State) SetEditCommentId(id int64) {
	r.EditCommentId = id
}

func (r *State) EditComment() *models.Comment {
	if r.Posts == nil {
		r.InitPost()
	}
	if r.EditPost().Comments == nil {
		r.InitComment()
	}
	return &r.Posts[0].Comments[0]
}

