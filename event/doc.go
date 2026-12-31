// Package event contains types to deal with firing and handling events.
// An event fires into a Queue, which its owner runs: a UI's, at the end of
// its update. Nothing is shared by the whole process: each UI has its own.
// See docs/event.md.
package event
