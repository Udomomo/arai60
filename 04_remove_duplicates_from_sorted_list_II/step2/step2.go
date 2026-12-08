package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func deleteDuplicates(head *ListNode) *ListNode {
	// ダミーのNodeを用意することで、最後にheadを返すとき常にdummy.Nextとでき、走査中もheadを意識せずに済む。
	dummy := &ListNode{
		Val:  -1,
	}

	previousDistinctNode := dummy
	currentNode := head

	for currentNode != nil {
		if currentNode.Next == nil || currentNode.Val != currentNode.Next.Val {
			previousDistinctNode.Next = currentNode
			previousDistinctNode = currentNode
		} else {
			for currentNode.Next != nil && currentNode.Val == currentNode.Next.Val {
				currentNode = currentNode.Next
			}
		}
		currentNode = currentNode.Next
	}

	// 元のLinkedListのノードをそのままtailにセットしているため、最後に明示的にnilにしないと終端にならない。
	if (previousDistinctNode != nil) {
		previousDistinctNode.Next = nil
	}
	return dummy.Next
}
