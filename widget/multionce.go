package widget

import "sync"

// MultiOnce works like sync.Once, but can execute any number of functions.
type MultiOnce struct {
	once  sync.Once
	funcs []func()
}

// Append adds f to the list of functions to be executed. If Do has been called already,
// calling Append will do nothing.
func (m *MultiOnce) Append(f func()) {
	m.funcs = append(m.funcs, f)
}

// Do runs the functions added with Append, in order, once: calling it
// again does nothing.
func (m *MultiOnce) Do() {
	m.once.Do(func() {
		defer func() {
			m.funcs = nil
		}()

		for _, f := range m.funcs {
			f()
		}
	})
}
