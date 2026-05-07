package state

import (
	"forum/src/models"
	"sort"
)

func (r *State) SetPosts(posts models.Posts) *State {
	r.Posts = posts
	sort.Slice(r.Posts, func(i, j int) bool {
		return r.Posts[i].TimestampString > r.Posts[j].TimestampString
	})
	return r
}
