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
				// 重複区間のskipの際もpreviousDistinctNode.Nextだけ更新することで、
				// 出力LinkedListのtailが毎回更新され、最終的に終端のpointerが必ずnilになる。
				// previousDistinctNode自体は、値が変わらない限り更新されない。
				previousDistinctNode.Next = currentNode.Next
			}
		}
		currentNode = currentNode.Next
	}
	return dummy.Next
}
