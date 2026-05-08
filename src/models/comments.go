package models

import (
	"errors"
	"forum/src/db"
	"forum/src/utils"
)

type Comments []Comment

func (u *User) GetCommentsByUserId() (Comments, error) {
	var comments Comments
	var err error
	comment_rows, err := db.GetCommentsByUserId(u.Id)
	if err != nil {
		return comments, err
	}
	for _, comment_row := range comment_rows {
		var comment Comment
		comment.FromCommentRow(&comment_row)
		t, err := utils.ConvertStringToTime(comment.TimestampString)
		if err != nil {
			err = errors.Join(utils.GetFunctionName(), err)
			return Comments{}, err
		}
		comment.TimestampString = utils.ConvertTimeToString(t)
		comments = append(comments, comment)
	}
	return comments, nil
}
