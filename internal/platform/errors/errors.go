package errors

type Public struct {
	Code int
	Msg  string
}

func (e *Public) Error() string { return e.Msg }
func Invalid(msg string) error  { return &Public{400, msg} }

var Denied = &Public{403, "无权操作"}
var Unauthorized = &Public{401, "请重新登录"}
