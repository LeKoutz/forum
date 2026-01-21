package models

import (
	"errors"
	"forum/src/utils"
)

type Comments []Comment

func GetCommentsByPostId(postId int64) (Comments, error) {
	rows, err := DB.Query(`
	SELECT
	c.id,
	c.post_id,
	c.user_id,
	c.body,
	c.timestamp,
	u.username
	FROM comments c
	JOIN users u ON c.user_id = u.id
	WHERE c.post_id = ?
	ORDER BY c.timestamp ASC`, postId)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return Comments{}, err
	}
	defer rows.Close()
	var comments Comments
	for rows.Next() {
		var comment Comment
		var ts string
		err = rows.Scan(
			&comment.Id,
			&comment.PostId,
			&comment.UserId,
			&comment.Body,
			&ts,
			&comment.Username,
		)
		if err != nil {
			err = errors.Join(utils.GetFunctionName(), err)
			return Comments{}, err
		}
		t, err := utils.ConvertStringToTime(ts)
		if err != nil {
			err = errors.Join(utils.GetFunctionName(), err)
			return Comments{}, err
		}
		comment.TimestampString = utils.ConvertTimeToString(t)
		comments = append(comments, comment)
	}
	return comments, nil
}