package scheduler

import (
	"time"
	"example.com/go53/queue"
)

func Expire(store *queue.Store, cutoff time.Time) int { return store.DeleteBefore(cutoff) }
