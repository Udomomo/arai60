package main

import "slices"

type Stack struct {
	list []rune
}

func (s *Stack) Push(r rune) {
	s.list = append(s.list, r)
}

func (s *Stack) Pop() rune {
	if (s.IsEmpty()) {
		panic("Cannot pop element from empty stack")
	}

	size := len(s.list)

	last := s.list[size - 1]
	s.list = slices.Delete(s.list, size - 1, size)
	return last
}

func (s *Stack) IsEmpty() bool {
	return len(s.list) == 0
}

func isValid(s string) bool {
	stack := Stack{}
	for _, r := range(s) {
		parenCounterpart := parenCounterpart(r)
		if parenCounterpart == nil {
			stack.Push(r)
			continue
		}

		// 閉じカッコが渡された場合、有効な文であればひとつ前に必ず対の開きカッコがあるはずなので、なければfalseを返す。
		if stack.IsEmpty() || stack.Pop() != *parenCounterpart {
			return false
		}
	}

	// 開きカッコだけが残っている場合などは無効な文である。
	return stack.IsEmpty()
}

// 閉じカッコが渡された場合、対となる開きカッコを返す。それ以外の場合はnilを返す。
func parenCounterpart(r rune) *rune {
	var counterpart rune

	switch (r) {
	case ')':
		counterpart = '('
	case '}':
		counterpart = '{'
	case ']':
		counterpart = '['
	default:
		return nil
	}

	return &counterpart
}
