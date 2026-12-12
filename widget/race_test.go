//go:build race

package widget_test

// raceEnabled is whether the tests run under the race detector, where
// sync.Pool drops items at random, so allocations through a pool vary:
// Ebitengine's draws and text layout, regexp's matchers.
const raceEnabled = true
