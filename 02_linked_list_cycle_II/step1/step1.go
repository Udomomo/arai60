package main

type ListNode struct {
	Val int
	Next *ListNode
}

func detectCycle(head *ListNode) *ListNode {
	fast, slow := head, head

	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next

		if (fast == slow) {
			return findRootOfLoop(head, fast)
		}
	}

	return nil
}

func findRootOfLoop(head *ListNode, collidedNode *ListNode) *ListNode {
	fromHead, fromCollision := head, collidedNode

	for fromHead != fromCollision {
		fromHead = fromHead.Next
		fromCollision = fromCollision.Next
	}

	return fromHead
}

