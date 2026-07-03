package errpkg

import "fmt"

type TraceError struct {
	trace   error
	message string
}

func NewTraceError(message string, trace error) *TraceError {
	return &TraceError{trace: trace, message: message}
}

func (err *TraceError) Error() string {
	return fmt.Sprintf("[ERROR] %s\n[TRACE] %+v\n", err.message, err.trace)
}
