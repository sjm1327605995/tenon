package ui

import (
	"context"
	"sync/atomic"
	"time"
)

// AsyncState holds the current result of a lifecycle-bound asynchronous task
// created by UseAsync.
type AsyncState[T any] struct {
	Data    T
	Err     error
	Loading bool
	Reload  func()
}

type asyncStateData[T any] struct {
	data    T
	err     error
	loading bool
}

// UseAsync runs an asynchronous task tied to the component's lifecycle.
// It automatically cancels the in-flight context.Context when deps change,
// Reload is called, or the component unmounts, ignores stale completions,
// and marshals state updates back onto the UI thread via Post.
func UseAsync[T any](fn func(context.Context) (T, error), deps ...any) AsyncState[T] {
	state, setState := UseState(asyncStateData[T]{loading: fn != nil})
	version, setVersion := UseState(0)
	genRef := UseRef(uint64(0))
	fnRef := UseRef(fn)
	*fnRef = fn

	allDeps := make([]any, 0, len(deps)+1)
	allDeps = append(allDeps, version)
	allDeps = append(allDeps, deps...)

	UseEffect(func() Cleanup {
		task := *fnRef
		if task == nil {
			var zero T
			setState(asyncStateData[T]{data: zero, err: nil, loading: false})
			return nil
		}
		myGen := atomic.AddUint64(genRef, 1)
		ctx, cancel := context.WithCancel(context.Background())
		setState(asyncStateData[T]{data: state.data, err: nil, loading: true})

		go func() {
			data, err := task(ctx)
			if ctx.Err() != nil || atomic.LoadUint64(genRef) != myGen {
				return
			}
			Post(func() {
				if atomic.LoadUint64(genRef) != myGen {
					return
				}
				setState(asyncStateData[T]{data: data, err: err, loading: false})
			})
		}()

		return func() {
			atomic.AddUint64(genRef, 1)
			cancel()
		}
	}, allDeps...)

	reload := UseCallback(func() {
		setVersion(version + 1)
	}, version)

	return AsyncState[T]{
		Data:    state.data,
		Err:     state.err,
		Loading: state.loading,
		Reload:  reload,
	}
}

// UseDebounce returns a debounced copy of value that only updates after delay
// has elapsed without further changes. Pending timers are automatically
// canceled on new updates or component unmount.
func UseDebounce[T any](value T, delay time.Duration) T {
	debounced, setDebounced := UseState(value)
	UseEffect(func() Cleanup {
		if delay <= 0 {
			setDebounced(value)
			return nil
		}
		var canceled atomic.Bool
		timer := time.AfterFunc(delay, func() {
			if canceled.Load() {
				return
			}
			Post(func() {
				if !canceled.Load() {
					setDebounced(value)
				}
			})
		})
		return func() {
			canceled.Store(true)
			timer.Stop()
		}
	}, value, delay)
	return debounced
}
