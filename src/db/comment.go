package db

import (
	"errors"
	"forum/src/utils"
)

type CommentRow struct{
	Id int64;
	PostId int64;
	UserId int64;
	Body string;
	TimestampString string
}

func AddComment(c *CommentRow) error {
	res, err := db.Exec(
		"INSERT INTO comments (post_id, user_id, body, timestamp) VALUES (?, ?, ?, ?)",
		c.PostId,
		c.UserId,
		c.Body,
		utils.GetCurrentTimestamp(),
	)
	c.Id, err = res.LastInsertId()
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	return nil
}

func (c *CommentRow) GetCommentById() error {
	err := db.QueryRow(
		`SELECT id, post_id, user_id, body, timestamp
		FROM comments
		WHERE id = ?`, c.Id).Scan(&c.Id, &c.PostId, &c.UserId, &c.Body, &c.TimestampString)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	return nil
}

func (c *CommentRow) Delete() error {
	tx, err := db.Begin()
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	_, err = tx.Exec("DELETE FROM reactions WHERE comment_id = ?", c.Id)
	if err != nil {
		tx.Rollback()
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	_, err = tx.Exec("DELETE FROM comments WHERE id = ?", c.Id)
	if err != nil {
		tx.Rollback()
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	_, err = tx.Exec("DELETE FROM notifications WHERE comment_id = ?", c.Id)
	if err != nil {
		tx.Rollback()
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	return tx.Commit()
}

func (c *CommentRow) Update() error {
	_, err := db.Exec("UPDATE comments SET body = ? WHERE id = ?", c.Body, c.Id)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	return nil
}
