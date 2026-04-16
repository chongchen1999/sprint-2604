package main

import (
	"errors"
	"fmt"
)

// ==================== Exercise 1: Generic Stack ====================

var ErrEmptyStack = errors.New("stack is empty")

type Stack[T any] struct {
	items []T
}

func (s *Stack[T]) Push(item T) {
	s.items = append(s.items, item)
}

func (s *Stack[T]) Pop() (T, error) {
	var zero T
	if len(s.items) == 0 {
		return zero, ErrEmptyStack
	}
	item := s.items[len(s.items)-1]
	s.items = s.items[:len(s.items)-1]
	return item, nil
}

func (s *Stack[T]) Peek() (T, error) {
	var zero T
	if len(s.items) == 0 {
		return zero, ErrEmptyStack
	}
	return s.items[len(s.items)-1], nil
}

func (s *Stack[T]) Size() int {
	return len(s.items)
}

func main() {
	fmt.Println("=== Int Stack ===")
	s := &Stack[int]{}

	s.Push(10)
	s.Push(20)
	s.Push(30)
	fmt.Printf("Size: %d\n", s.Size())

	if top, err := s.Peek(); err == nil {
		fmt.Printf("Peek: %d\n", top)
	}

	for s.Size() > 0 {
		val, _ := s.Pop()
		fmt.Printf("Pop: %d\n", val)
	}

	// Pop from empty stack
	_, err := s.Pop()
	if errors.Is(err, ErrEmptyStack) {
		fmt.Printf("Error: %v\n", err)
	}

	fmt.Println("\n=== String Stack ===")
	ss := &Stack[string]{}
	ss.Push("hello")
	ss.Push("world")
	fmt.Printf("Size: %d\n", ss.Size())
	val, _ := ss.Pop()
	fmt.Printf("Pop: %s\n", val)
}
