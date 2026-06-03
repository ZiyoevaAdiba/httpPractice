package models

type Event struct {
	caller string
	action string
}

func NewEvent(caller string, action string) *Event {
	return &Event{caller: caller, action: action}
}

func (event *Event) Report() string {
	return event.caller + " : " + event.action
}
