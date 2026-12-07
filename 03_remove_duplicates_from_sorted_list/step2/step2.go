package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func deleteDuplicates(head *ListNode) *ListNode {
	if head == nil {
		return nil
	}

	from, current := head, head
	for current != nil && current.Next != nil {
		next := current.Next
		if (next.Val != current.Val) {
			from.Next = next
			from = next
		}
		current = next
	}

	from.Next = nil
	return head
}
