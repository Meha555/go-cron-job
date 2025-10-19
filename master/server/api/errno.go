package api

import "encoding/json"

var (
	// common
	ErrOk               = New(0, "ok")
	ErrInvalidRequest   = New(10000, "invalid request")
	ErrParseParam       = New(10001, "parse param failed")
	ErrInvalidBody      = New(10002, "invalid body")
	ErrInternal         = New(10003, "internal error")
	ErrMethodNotAllowed = New(10004, "method not allowed")

	// job
	ErrKillJobFailed = New(20000, "kill job failed")

	// worker
	ErrnoDiscoverWorkerFailed = New(30000, "discover worker failed")
)

type Errno struct {
	Code int    `json:"code"`
	Msg  string `json:"msg"`
}

func (e *Errno) String() string {
	jsonStr, _ := json.Marshal(e)
	return string(jsonStr)
}

func (e *Errno) Error() string {
	return e.Msg
}

func New(code int, msg string) Errno {
	return Errno{
		Code: code,
		Msg:  msg,
	}
}
