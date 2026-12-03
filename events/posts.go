package events

import "go.laravel.com/broadcast"

type PostCreated struct {
	PostID int64  `json:"post_id"`
	Title  string `json:"title"`
}

func (PostCreated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("posts")}
}

func (PostCreated) BroadcastAs() string {
	return "post.created"
}

type PostProcessed struct {
	PostID int64 `json:"post_id"`
}

func (PostProcessed) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("posts")}
}

func (PostProcessed) BroadcastAs() string {
	return "post.processed"
}
