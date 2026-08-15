package message

import "errors"

var ErrInvalid = errors.New("invalid mailqueue value")

func Validate(e MailJob) error {
	if e.ID == "" { return ErrInvalid }
	if e.Priority <= 0 { return ErrInvalid }
	return nil
}
