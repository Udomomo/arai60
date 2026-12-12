package main

import (
	"math"
	"strconv"
)

type ListNode struct {
	Val  int
	Next *ListNode
}

func addTwoNumbers(l1 *ListNode, l2 *ListNode) *ListNode {
    sum := parseNumber(l1) + parseNumber(l2)
		return buildLinkedList(sum)
}

func parseNumber(head *ListNode) int {
	number := 0
	digit := 0

	currentNode := head
	for currentNode != nil {
		number += currentNode.Val * (int(math.Pow(float64(10), float64(digit))))
		currentNode = currentNode.Next
		digit++
	}

	return number
}

func buildLinkedList(number int) *ListNode {
	current := number
	digit := len(strconv.Itoa(current))
	var head *ListNode = nil

	for {
		val := current / (int(math.Pow(10, float64(digit - 1))))
		node := ListNode {
			Val: val,
			Next: head,
		}
		
		current = current % (int(math.Pow(10, float64(digit - 1))))
		head = &node
		digit--

		if digit <= 0 {
			break
		}
	}

	return head
}