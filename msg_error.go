package analytics

import "errors"

const ErrorEvent = "error"

var _ Message = (ErrorMessage)(nil)

type ErrorMessage interface {
	Message
	ErrorText() string
}

func NewErrorMessage(err error) ErrorMessage {
	return &errorMessage{
		message: newMessage(ErrorEvent),
		err:     err,
	}
}

var _ Message = (*errorMessage)(nil)

type errorMessage struct {
	message
	err error
}

func (e *errorMessage) ErrorText() string {
	return e.err.Error()
}

// Validate requires an error to report. The error being reported does not make
// the message invalid.
func (e *errorMessage) Validate() error {
	if e.err == nil {
		return errors.New("error message has no error")
	}
	return e.message.Validate()
}
