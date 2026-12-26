package events

import "github.com/wailsapp/wails/v3/pkg/application"

type Event[T any] string

func (e Event[T]) Emit(data T) {
	application.Get().Event.Emit(string(e), data)
}

func (e Event[T]) On(handler func(T)) func() {
	app := application.Get()
	return app.Event.On(string(e), func(ev *application.CustomEvent) {
		data, ok := ev.Data.(T)
		if !ok {
			return
		}
		handler(data)
	})
}

type Signal string

func (s Signal) Emit() {
	application.Get().Event.Emit(string(s))
}

func (s Signal) On(handler func()) func() {
	return application.Get().Event.On(string(s), func(*application.CustomEvent) {
		handler()
	})
}
