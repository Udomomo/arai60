package main

type ListNode struct {
	Val int
	Next *ListNode
}

func detectCycle(head *ListNode) *ListNode {
	pointerCollidedNode := findPointerCollidedNode(head)
	if (pointerCollidedNode == nil) {
		return nil
	}
	
	return findCycleEntry(head, pointerCollidedNode)
}

// fastとslowの2つのpointerを使い、衝突するNodeがあればそのpointerを返す。
func findPointerCollidedNode(head *ListNode) *ListNode {
	fast, slow := head, head
	for fast != nil && fast.Next != nil {
		fast = fast.Next.Next
		slow = slow.Next

		if fast == slow {
			return fast
		}
	}

	return nil
}

// ループの根元は開始Nodeとpointerが衝突したNodeから等距離にあることを利用し、根元を検出する。
func findCycleEntry(head, pointerCollidedNode *ListNode) *ListNode {
	fromHead, fromPointerCollidedNode := head, pointerCollidedNode
	for fromHead != fromPointerCollidedNode {
		fromHead = fromHead.Next
		fromPointerCollidedNode = fromPointerCollidedNode.Next
	}

	return fromHead
}
