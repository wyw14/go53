package main

import (
	"context"
	"fmt"
	"time"
	"example.com/go53/message"
	"example.com/go53/scheduler"
)

func main() {
	v := message.MailJob{ID:"demo", State:"new", UpdatedAt:time.Now()}
	err := scheduler.Process(context.Background(), []message.MailJob{v}, func(got message.MailJob) error { fmt.Println(got.ID); return nil })
	if err != nil { panic(err) }
}
