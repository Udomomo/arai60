package main

import "slices"

type ListNode struct {
	Val  int
	Next *ListNode
}

func deleteDuplicates(head *ListNode) *ListNode {
	distinctValueList := countNodeValue(head)
	return linkDistinctNodes(distinctValueList)
}

// LinkedListに出現する値の回数をカウントし、一度のみ出現した値の配列を返す。
func countNodeValue(head *ListNode) []int {
	distinctValues := []int{}

	current := head
	count := 0

	for current != nil {
		if current.Next == nil || current.Val != current.Next.Val {
			if count == 0 {
				distinctValues = append(distinctValues, current.Val)
			}
			count = 0
		} else {
			count++
		}

		current = current.Next
	}

	return distinctValues
}

// 出現回数が1だった値を使ってLinkedListを作る。
func linkDistinctNodes(distinctValueList []int) *ListNode {
	var head *ListNode = nil

	// pointerをつなぐため、配列を逆からたどる。
	for _, v := range slices.Backward(distinctValueList) {
		listNode := ListNode{
			Val:  v,
			Next: head,
		}
		head = &listNode
	}

	return head
}
