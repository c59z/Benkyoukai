package service

// BusinessError carries the explicitly defined application error and optional data.
type BusinessError struct {
	Code int
	Msg  string
	Data any
}

func (e *BusinessError) Error() string { return e.Msg }

func badRequest(message string) error {
	return &BusinessError{Code: 400, Msg: message}
}
