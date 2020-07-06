package utils

import "sync"

type EventListener struct {
	rwMutex *sync.RWMutex
	name    string
	event   map[string][]chan string
}

var eventListener *EventListener

func NewEventListener(name string) *EventListener {
	if eventListener == nil {
		logger.Info("[NEW EVENT LISTENER] - ", name)
		eventListener = new(EventListener)
		eventListener.rwMutex = new(sync.RWMutex)
		eventListener.name = name
	}

	return eventListener
}

func (re *EventListener) RegisterEvent(e string, ch chan string) {
	re.rwMutex.Lock()
	defer re.rwMutex.Unlock()
	if re.event == nil {
		re.event = make(map[string][]chan string)
	}

	if _, ok := re.event[e]; ok {
		re.event[e] = append(re.event[e], ch)
	} else {
		re.event[e] = []chan string{ch}
	}

}

func (re *EventListener) DeregisterEvent(e string, ch chan string) {
	re.rwMutex.Lock()
	defer re.rwMutex.Unlock()
	if _, ok := re.event[e]; ok {
		for i := range re.event[e] {
			if re.event[e][i] == ch {
				re.event[e] = append(re.event[e][:i], re.event[e][i+1:]...)
				break
			}
		}
	}

}

func (re *EventListener) Emit(e string, response string) {
	re.rwMutex.Lock()
	defer re.rwMutex.Unlock()
	if _, ok := re.event[e]; ok {
		for _, handler := range re.event[e] {
			go func(handler chan string) {
				handler <- response
			}(handler)
		}
	}

}
