package main

type Element[T any] interface {
	// 他のElementとの優先度を比較する関数。自分の方が優先度が高ければ1、同じなら0、低ければ-1を返す。
	compare(element T) int
}

type Heap[T Element[T]] []T

func (h Heap[T]) Len() int {
	return len(h)
}

func (h *Heap[T]) Push(val T) {
	heap := *h
	heap = append(heap, val)
	*h = heap

	currentIndex := h.Len() - 1
	for currentIndex > 0 {
		parentIndex := (currentIndex - 1) / 2
		if heap[currentIndex].compare(heap[parentIndex]) <= 0 {
			break
		}
		heap[currentIndex], heap[parentIndex] = heap[parentIndex], heap[currentIndex]
		currentIndex = parentIndex
	}
}

func (h *Heap[T]) Pop() T {
	heap := *h
	old := heap[0]
	lastIndex := h.Len() - 1
	heap[0] = heap[lastIndex]
	heap = heap[:lastIndex]
	*h = heap

	oldRootIndex := 0
	for oldRootIndex < heap.Len() && oldRootIndex*2+1 < heap.Len() {
		leftChildIndex := oldRootIndex*2 + 1
		rightChildIndex := leftChildIndex + 1

		var priorChildIndex int
		if rightChildIndex >= heap.Len() || heap[rightChildIndex].compare(heap[leftChildIndex]) < 0 {
			priorChildIndex = leftChildIndex
		} else {
			priorChildIndex = rightChildIndex
		}

		if heap[oldRootIndex].compare(heap[priorChildIndex]) >= 0 {
			break
		}

		heap[oldRootIndex], heap[priorChildIndex] = heap[priorChildIndex], heap[oldRootIndex]
		oldRootIndex = priorChildIndex
	}

	return old
}

type Nums struct {
	num1 int
	num2 int
}

func (n Nums) Sum() int {
	return n.num1 + n.num2
}

func (n Nums) compare(nums Nums) int {
	diff := n.Sum() - nums.Sum()
	if diff > 0 {
		return 1
	} else if diff == 0 {
		return 0
	} else {
		return -1
	}
}

func kSmallestPairs(nums1 []int, nums2 []int, k int) [][]int {
	heap := Heap[Nums]{}
	for _, num1 := range nums1 {
		for _, num2 := range nums2 {
			heap.Push(Nums{num1, num2})
			if heap.Len() > k {
				heap.Pop()
			}
		}
	}

	var result [][]int
	for i := heap.Len() - 1; i >= 0; i-- {
		popped := heap.Pop()
		result = append(result, []int{popped.num1, popped.num2})
	}

	return result
}
