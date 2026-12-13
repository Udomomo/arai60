package main

import "slices"

type ListNode struct {
	Val  int
	Next *ListNode
}

type Stack struct {
	list []int
}

func (s *Stack) Push(value int) {
	s.list = append(s.list, value)
}

func (s *Stack) Pop() int {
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

func reverseList(head *ListNode) *ListNode {
		stack := Stack{}
    currentNode := head
		for currentNode != nil {
			stack.Push(currentNode.Val)
			currentNode = currentNode.Next
		}

		dummyNode := ListNode {
			Val: -5001,
		}
		reverseListTail := &dummyNode

		for !stack.IsEmpty() {
			node := ListNode {
				Val: stack.Pop(),
			}
			reverseListTail.Next = &node
			reverseListTail = &node
		}

		return dummyNode.Next
}