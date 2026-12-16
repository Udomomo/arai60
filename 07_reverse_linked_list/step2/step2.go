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
	dummyHead := ListNode {
		Val: -5001,
	}
	
	recursivePushAndPop(head, stack, &dummyHead)
	return dummyHead.Next
}

func recursivePushAndPop(node *ListNode, stack Stack, dummyHead *ListNode) *ListNode {
	if (node == nil) {
		return dummyHead
	}
	stack.Push(node.Val)

	reverseListTail := recursivePushAndPop(node.Next, stack, dummyHead)
	newNode := ListNode {
		Val: stack.Pop(),
	}
	reverseListTail.Next = &newNode
	return &newNode
}
