package main

type KthLargest struct {
	k        int
	kthIndex int
	nums MinHeap
}

// GoにはPriorityQueueのデータ型がないので、配列を使ってHeapを実装する。
type MinHeap []int

func (heap MinHeap) Len() int {
	return len(heap)
}

func (heap *MinHeap) Append(val int) {
	*heap = append(*heap, val)
}

// MinHeapに要素を追加する。
func (heap *MinHeap) addToMinHeap(val int) {
	heap.Append(val)
	h := *heap

	index := h.Len() - 1
	// 親要素と値を比較し、子が親より小さければ入れ替え(sift-up)を行う。
	for index >= 0 {
		parentIndex := (index - 1) / 2
		if h[parentIndex] <= h[index] {
			break
		}
		h[parentIndex], h[index] = h[index], h[parentIndex]
		index = parentIndex
	}
}

// MinHeapから最小値を除外し、構造を修正する。
func (heap *MinHeap) extractMinFromMinHeap() {
	h := *heap

	// 最小値の除外において、根を消そうとしてh = h[1:]としてしまうと、全要素のindexがずれてしまい木構造全体が崩壊しうる。
	// そこで、末尾の値を根にコピーしたうえで末尾を削る。これによりもともと根にあった最小値は消え、コピーしてきた新しい根以外の部分は木構造が保たれる。
	lastIndex := h.Len() - 1
	h[0] = h[lastIndex]
	h = h[:lastIndex]
	*heap = h

	// 新しい根の値を正しい位置に移動させる。左右の子のうち値が小さい方と比較し、親が子より大きければ入れ替え(sift-down)を行う。
	oldRootIndex := 0
	for {
		leftChildIndex := 2*oldRootIndex + 1
		if leftChildIndex > h.Len()-1 {
			break
		}
		rightChildIndex := leftChildIndex + 1

		var smallerChildIndex int
		if rightChildIndex <= h.Len()-1 && h[rightChildIndex] < h[leftChildIndex] {
			smallerChildIndex = rightChildIndex
		} else {
			smallerChildIndex = leftChildIndex
		}

		if h[oldRootIndex] <= h[smallerChildIndex] {
			break
		}

		h[oldRootIndex], h[smallerChildIndex] = h[smallerChildIndex], h[oldRootIndex]
		oldRootIndex = smallerChildIndex
	}
}

func Constructor(k int, nums []int) KthLargest {
	kthLargest := KthLargest{
		k:        k,
		kthIndex: 0,
		nums:     MinHeap{},
	}

	for _, num := range nums {
		kthLargest.Add(num)
	}

	return kthLargest
}

// 最小値を先頭に持つMinHeapを作り、そのMinHeapの大きさをk個以下に保つ。k+1個以上になったら最小値を除外したうえでHeapを直す。
// これにより、MinHeapに含まれるのは常に大きい方からk個分の値となり、MinHeapのrootがk番目に大きい値となる。
func (this *KthLargest) Add(val int) int {
	this.nums.addToMinHeap(val)

	if len(this.nums) <= this.k {
		return this.nums[0]
	}

	this.nums.extractMinFromMinHeap()

	return this.nums[0]
}
