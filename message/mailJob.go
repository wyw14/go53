package message

import "time"

type MailJob struct {
	ID string
	State string
	Priority int
	Enabled bool
	Tags map[string]string
	UpdatedAt time.Time
}

func (e MailJob) Clone() MailJob {
	out := e
	out.Tags = e.Tags
	return out
}

func (e *MailJob) AddTag(key, value string) {
	if e.Tags == nil { e.Tags = make(map[string]string) }
	e.Tags[key] = value
}
