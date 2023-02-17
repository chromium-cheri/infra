// Package containing simple custom stack implementation.
// Limited or no error handling on internal use case.
package main

import "strings"

func NewStack() *stack {
	return &stack{[]string{}, 0}
}

type stack struct {
	Items []string
	Size  int
}

func (s *stack) Push(new string) {
	s.Items = append(s.Items, new)
	s.Size += 1
}

func (s *stack) Pop() string {
	Size := s.Items[s.Size-1]
	s.Size -= 1
	return Size
}

func (s *stack) Top() string {
	return s.Items[s.Size-1]
}

func (s *stack) IsEmpty() bool {
	return s.Size == 0
}

// Returns the reversed stack as a list. I.e. the top element of the stack
// be the first element of the list.
// It is used to return a list where pks with more dependencies are earlier.
func (s *stack) Reversed() []string {
	topOrder := make([]string, s.Size)
	for t, i := 0, s.Size-1; t < s.Size; t, i = t+1, i-1 {
		topOrder[t] = s.Items[i]
	}
	return topOrder
}

func (s *stack) String() string {
	return strings.Join(s.Items, " ")
}
