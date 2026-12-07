package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func deleteDuplicates(head *ListNode) *ListNode {
	if (head == nil) {
		return nil
	}

	current := head
	for current != nil {
		next := linkToBiggerNode(current)
		current.Next = next
		current = next
	}
	
	return head
}

// Nodeを辿り、自分より値が大きくなったNodeのポインタを返す。終端にたどり着いた場合はnilを返す。
func linkToBiggerNode(currentNode *ListNode) *ListNode {
	current, next := currentNode, currentNode.Next
	for next != nil && next.Val == current.Val {
		current, next = next, next.Next
	}

	return next
}