package service

import "go-crontab/common/model"

type JobEventType int

func (je JobEventType) String() (str string) {
	switch je {
	case kJobEventAdd:
		str = "ADD"
	case kJobEventRemove:
		str = "REMOVE"
	case kJobEventKill:
		str = "KILL"
	default:
		panic("unknown job event type")
	}
	return
}

const (
	kJobEventAdd JobEventType = iota
	kJobEventRemove
	kJobEventKill
)

// JobEvent 表示watch观察到的变化事件
type JobEvent struct {
	EventType JobEventType
	Job       *model.Job
}
