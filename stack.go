package stack

import "reflect"

// Stack is a generic stack with type parameter T.
type Stack[T any] struct {
	elements []T
}

func NewStack[T any]() Stack[T] {
	st := Stack[T]{
		elements: make([]T, 0),
	}

	return st
}

// Push adds an element to the top of the stack.
func (s *Stack[T]) Push(element T) {
	s.elements = append(s.elements, element)
}

// Pop removes the top element from the stack and returns it.
func (s *Stack[T]) Pop() T {
	if len(s.elements) == 0 {
		var zero T
		return zero
	}
	element := s.elements[len(s.elements)-1]
	s.elements = s.elements[:len(s.elements)-1]
	return element
}

// Peek returns the top element of the stack without removing it.
func (s *Stack[T]) Peek() T {
	if len(s.elements) == 0 {
		var zero T
		return zero
	}
	return s.elements[len(s.elements)-1]
}

// IsEmpty checks if the stack is empty.
func (s *Stack[T]) IsEmpty() bool {
	return len(s.elements) == 0
}

// Contains checks if the stack already contains a value.
// Returns false if stack type is not a comparable.
func (s *Stack[T]) Contains(element T) bool {
	if !reflect.TypeOf(element).Comparable() {
		return false
	}

	u := reflect.ValueOf(element)

	for _, item := range s.elements {
		v := reflect.ValueOf(item)
		if v.Equal(u) {
			return true
		}
	}

	return false
}
