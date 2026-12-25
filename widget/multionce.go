package widget

// multiOnce runs any number of functions once, as a widget builds itself
// on its first use. Like the widgets, it is for one goroutine.
type multiOnce struct {
	funcs []func()
	done  bool
}

// Append adds f to the functions Do runs; once Do has run, f is dropped,
// never to run.
func (m *multiOnce) Append(f func()) {
	if !m.done {
		m.funcs = append(m.funcs, f)
	}
}

// Do runs the functions added with Append, in order, the first time it is
// called; calling it again, also from one of them, does nothing.
func (m *multiOnce) Do() {
	if m.done {
		return
	}
	m.done = true
	funcs := m.funcs
	m.funcs = nil
	for _, f := range funcs {
		f()
	}
}
