// Package datastructures holds generic data structures: a stack.
package datastructures

import "fmt"

// Stack is a stack of pointers to values, the last pushed on top.
type Stack[K any] struct {
	values []*K
}

// Push puts value on top of the stack.
func (stack *Stack[K]) Push(value *K) {
	stack.values = append(stack.values, value)
}

// Pop takes the value on top off the stack, holding it no longer, and
// returns it; nil when the stack is empty.
func (stack *Stack[K]) Pop() *K {
	n := len(stack.values)
	if n == 0 {
		return nil
	}
	result := stack.values[n-1]
	stack.values[n-1] = nil
	stack.values = stack.values[:n-1]
	return result
}

// Top returns the value on top of the stack, leaving it there; nil when the
// stack is empty.
func (stack *Stack[K]) Top() *K {
	if len(stack.values) > 0 {
		return stack.values[len(stack.values)-1]
	}
	return nil
}

// Size returns the number of values on the stack.
func (stack *Stack[K]) Size() int {
	return len(stack.values)
}

// Clear empties the stack.
func (stack *Stack[K]) Clear() {
	stack.values = nil
}

func (stack *Stack[K]) String() string {
	result := ""
	for _, val := range stack.values {
		if len(result) > 0 {
			result += ", "
		}
		result += fmt.Sprintf("%v", *val)
	}
	return result
}
