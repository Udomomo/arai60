package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
	carry := 0
	current1 := l1
	current2 := l2

	// 最後にheadをdummyNode.Nextの形で返せるように、ダミーのノードを配置しておく。
	dummyNode := ListNode{
		Val: -1,
	}
	sumTail := &dummyNode

	for current1 != nil || current2 != nil || carry != 0 {
		val1, val2 := 0, 0
		if current1 != nil {
			val1 = current1.Val
		}
		if current2 != nil {
			val2 = current2.Val
		}

		sum := val1 + val2
		node := ListNode{
			Val: (sum + carry) % 10,
		}
		sumTail.Next = &node
		sumTail = &node

		carry = (sum + carry) / 10
		if current1 != nil {
			current1 = current1.Next
		}
		if current2 != nil {
			current2 = current2.Next
		}
	}

	return dummyNode.Next
}
