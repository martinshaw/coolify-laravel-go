package events

import "go.laravel.com/broadcast"

type DemoPing struct {
	Message string `json:"message"`
	SentAt  string `json:"sent_at"`
}

func (DemoPing) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("demo")}
}

func (DemoPing) BroadcastAs() string {
	return "demo.ping"
}

type QueueRunUpdated struct {
	QueueRunID int64  `json:"queue_run_id"`
	Status     string `json:"status"`
}

func (QueueRunUpdated) BroadcastOn() []broadcast.Channel {
	return []broadcast.Channel{broadcast.Public("demo")}
}

func (QueueRunUpdated) BroadcastAs() string {
	return "queue_run.updated"
}
