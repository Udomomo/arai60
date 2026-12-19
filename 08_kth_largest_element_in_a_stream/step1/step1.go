package main

type KthLargest struct {
	k        int
	kthIndex int
	// GoにはPriorityQueueのデータ型がないので、自分で配列を使ってHeapを実装する必要がある。
	nums []int
}

func Constructor(k int, nums []int) KthLargest {
	kthLargest := KthLargest{
		k:        k,
		kthIndex: 0,
		nums:     []int{},
	}

	for _, num := range nums {
		kthLargest.Add(num)
	}

	return kthLargest
}

// 最小値を先頭に持つMinHeapを作り、そのMinHeapの大きさをk個以下に保つ。k+1個以上になったら最小値を除外したうえでHeapを直す。
// これにより、MinHeapに含まれるのは常に大きい方からk個分の値となり、MinHeapのrootがk番目に大きい値となる。
func (this *KthLargest) Add(val int) int {
	this.nums = append(this.nums, val)

	addToMinHeap(this)

	if len(this.nums) <= this.k {
		return this.nums[0]
	}

	this.extractMinFromMinHeap()

	return this.nums[0]
}

// MinHeapに要素を追加する。
func addToMinHeap(this *KthLargest) {
	index := len(this.nums) - 1
	// 親要素と値を比較し、子が親より小さければ入れ替え(sift-up)を行う。
	for index >= 0 {
		parentIndex := (index - 1) / 2
		if this.nums[parentIndex] <= this.nums[index] {
			break
		}
		this.nums[parentIndex], this.nums[index] = this.nums[index], this.nums[parentIndex]
		index = parentIndex
	}
}

// MinHeapから最小値を除外し、構造を修正する。
func (this *KthLargest) extractMinFromMinHeap() {
	// 最小値の除外において、根を消そうとしてthis.nums[1:]としてしまうと、全要素のindexがずれてしまい木構造全体が崩壊しうる。
	// そこで、末尾の値を根にコピーしたうえで末尾を削る。これによりもともと根にあった最小値は消え、コピーしてきた新しい根以外の部分は木構造が保たれる。
	lastIndex := len(this.nums) - 1
	this.nums[0] = this.nums[lastIndex]
	this.nums = this.nums[:lastIndex]

	// 新しい根の値を正しい位置に移動させる。左右の子のうち値が小さい方と比較し、親が子より大きければ入れ替え(sift-down)を行う。
	oldRootIndex := 0
	for {
		leftChildIndex := 2*oldRootIndex + 1
		if leftChildIndex > len(this.nums)-1 {
			break
		}
		rightChildIndex := leftChildIndex + 1

		var smallerChildIndex int
		if rightChildIndex <= len(this.nums)-1 && this.nums[rightChildIndex] < this.nums[leftChildIndex] {
			smallerChildIndex = rightChildIndex
		} else {
			smallerChildIndex = leftChildIndex
		}

		if this.nums[oldRootIndex] <= this.nums[smallerChildIndex] {
			break
		}

		this.nums[oldRootIndex], this.nums[smallerChildIndex] = this.nums[smallerChildIndex], this.nums[oldRootIndex]
		oldRootIndex = smallerChildIndex
	}
}
