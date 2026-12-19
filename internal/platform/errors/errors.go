package errors

type Error struct {
	Code    int
	Message string
	Cause   error
}

func (e *Error) Error() string       { return e.Message }
func (e *Error) Unwrap() error       { return e.Cause }
func New(code int, msg string) error { return &Error{code, msg, nil} }
func Invalid(msg string) error       { return New(400, msg) }
func Denied() error                  { return New(403, "无权执行此操作") }
