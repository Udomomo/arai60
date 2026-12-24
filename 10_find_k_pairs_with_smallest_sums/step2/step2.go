package main

import "container/heap"

type Nums struct {
	num1   int
	num2   int
	index1 int
	index2 int
}

type PriorityQueue []Nums

func (pq *PriorityQueue) Push(nums any) {
	item := nums.(Nums)
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	queue := *pq
	last := queue[len(queue)-1]
	queue = queue[:len(queue)-1]
	*pq = queue
	return last
}

func (pq PriorityQueue) Len() int {
	return len(pq)
}

func (pq PriorityQueue) Less(i, j int) bool {
	ithNums := pq[i]
	jthNums := pq[j]

	return ithNums.num1+ithNums.num2 < jthNums.num1+jthNums.num2
}

func (pq *PriorityQueue) Swap(i, j int) {
	queue := *pq
	queue[i], queue[j] = queue[j], queue[i]
	*pq = queue
}

func kSmallestPairs(nums1 []int, nums2 []int, k int) [][]int {
	candidates := &PriorityQueue{}
	heap.Init(candidates)

	// nums1を行・nums2を列とし、各行の先頭をHeapに投入する。
	for i, num1 := range nums1 {
		// nums1の長さよりkが小さい場合、nums1の最初k行以内に最小合計値が必ずk個あるので、そこまでのみを投入すればよい。
		if i >= k {
			break
		}
		heap.Push(candidates, Nums{num1, nums2[0], i, 0})
	}

	var kSmallests [][]int
	count := 0

	// Heapから合計値が最小のものを取得し、その行にある次の組み合わせをHeapに投入する。
	for count < k && candidates.Len() > 0 {
		popped := heap.Pop(candidates).(Nums)
		kSmallests = append(kSmallests, []int{popped.num1, popped.num2})
		count++

		if popped.index2 < len(nums2)-1 {
			heap.Push(candidates, Nums{popped.num1, nums2[popped.index2+1], popped.index1, popped.index2 + 1})
		}
	}

	return kSmallests
}
