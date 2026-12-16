package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func reverseList(head *ListNode) *ListNode {
	var previousNode *ListNode
	currentNode := head

	// Nodeのpointerを、一つ前のNodeに張り替えていく。
	for currentNode != nil {
		nextNode := currentNode.Next
		currentNode.Next = previousNode
		previousNode = currentNode
		currentNode = nextNode
	}

	// forループを抜けた時点ではcurrentNodeはnilとなり、逆転したLinkedListの先頭のNodeはpreviousNodeにある。
	return previousNode
}
