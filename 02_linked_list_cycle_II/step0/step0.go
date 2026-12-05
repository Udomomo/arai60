package main

type ListNode struct {
	Val  int
	Next *ListNode
}

func detectCycle(head *ListNode) *ListNode {
	fast, slow := head, head

	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next

		if fast == slow {
			return findRootOfLoop(head, fast)
		}
	}

	return nil
}

func findRootOfLoop(head *ListNode, collidedNode *ListNode) *ListNode {
	fromHead, fromCollision := head, collidedNode

	nodesFromHead := map[*ListNode]bool{head: true}

	for {
		if _, ok := nodesFromHead[fromCollision]; ok {
			break
		}

		fromHead = fromHead.Next
		nodesFromHead[fromHead] = true

		fromCollision = fromCollision.Next
	}

	return fromHead
}
