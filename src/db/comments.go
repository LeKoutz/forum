package db

import (
	"errors"
	"forum/src/utils"
)

type CommentRows []CommentRow

func GetCommentsByUserId(id int64) (CommentRows, error) {
	var comments CommentRows
	rows, err := db.Query(`
	SELECT id, post_id, body, timestamp, user_id
	FROM comments
	WHERE user_id = ?`, id)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return comments, err
	}
	for rows.Next() {
		var comment CommentRow
		var ts string
		err = rows.Scan(&comment.Id, &comment.PostId, &comment.Body, &ts, &comment.UserId)
		if err != nil {
			err = errors.Join(utils.GetFunctionName(), err)
			return comments, err
		}
		t, err := utils.ConvertStringToTime(ts)
		if err != nil {
			err = errors.Join(utils.GetFunctionName(), err)
			return comments, err
		}
		comment.TimestampString = utils.ConvertTimeToString(t)
		comments = append(comments, comment)
	}
	return comments, nil
}

