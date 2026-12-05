package main

func detectCycle(head *ListNode) *ListNode {
	fast, slow := head, head
	
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next

		if fast == slow {
			return findCycleEntry(head, fast)
		}
	}

	return nil
}

func findCycleEntry(head, collidedNode *ListNode) *ListNode {
	fromHead, fromCollided := head, collidedNode

	for fromHead != fromCollided {
		fromHead = fromHead.Next
		fromCollided = fromCollided.Next
	}

	return fromHead
}

type ListNode struct {
	Val int
	Next *ListNode
}
