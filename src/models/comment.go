package models

import (
	"errors"
	"forum/src/db"
	"forum/src/ferror"
	"forum/src/utils"
)

type Comment struct {
	Id              int64
	PostId          int64
	UserId          int64
	Body            string
	Timestamp       int64
	TimestampString string
	Likes           int64
	Liked           bool
	Dislikes        int64
	Disliked        bool
	Username        string
}

func (c *Comment) ValidateComment() error {
	if len(c.Body) == 0 {
		return ferror.ErrorCommentEmpty
	}
	if len(c.Body) > 1000 {
		return ferror.ErrorCommentTooLong
	}
	return nil
}

func (c *Comment) ToCommentRow() *db.CommentRow {
	return &db.CommentRow{
		Id: c.Id,
		Body: c.Body,
		TimestampString: c.TimestampString,
		UserId: c.UserId,
		PostId: c.PostId,
	}
}

func (c *Comment) FromCommentRow(cr *db.CommentRow) {
	c = &Comment{
		Id: cr.Id,
		Body: cr.Body,
		TimestampString: cr.TimestampString,
		UserId: cr.UserId,
		PostId: cr.PostId,
	}
}

func (c *Comment) Add() error {
	var err error
	err = c.ValidateComment()
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	return db.AddComment(c.ToCommentRow())
}

func (c *Comment) GetReactions() error {
	var err error
	c.Likes, err = getLikesCountByCommentId((*c).Id)
	if err != nil {
		return err
	}
	c.Dislikes, err = getDislikesCountByCommentId((*c).Id)
	if err != nil {
		return err
	}
	return nil
}

func (c *Comment) GetReactionsByUserId(user_id int64) error {
	var err error
	(*c).Liked, err = HasUserLikedComment(user_id, (*c).Id)
	if err != nil {
		return err
	}
	(*c).Disliked, err = HasUserDislikedComment(user_id, (*c).Id)
	if err != nil {
		return err
	}
	return nil
}

func (c *Comment) GetById() error {
	var err error
	err = c.ToCommentRow().GetCommentById()
	t, err := utils.ConvertStringToTime(c.TimestampString)
	if err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	c.TimestampString = utils.ConvertTimeToString(t)
	return nil
}

func (c *Comment) Update() error {
	if err := c.ValidateComment(); err != nil {
		err = errors.Join(utils.GetFunctionName(), err)
		return err
	}
	return c.ToCommentRow().Update()
}
