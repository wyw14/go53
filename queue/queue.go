package queue

import "time"

type Job struct {
	ID       string
	Priority int
	At       time.Time
}
type Queue struct{ jobs []Job }

func (q *Queue) Push(j Job) { q.jobs = append(q.jobs, j) }
func (q *Queue) Pop() Job {
	best := 0
	for i := 1; i < len(q.jobs); i++ {
		a, b := q.jobs[i], q.jobs[best]
		if a.Priority > b.Priority || (a.Priority == b.Priority && a.At.Before(b.At)) {
			best = i
		}
	}
	j := q.jobs[best]
	q.jobs = append(q.jobs[:best], q.jobs[best+1:]...)
	return j
}
