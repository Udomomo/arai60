## Step1
直感的に思いついた、Setを構築する方法。nums1のuniqueな値を取り出し、そこにnums2の値があればそれがintersectionとなる。GoにはSet型はないが、値が全てtrueのMapで表現できる。[Effective Go](https://go.dev/doc/effective_go#maps) 
最後にMapのkeyから配列を作る部分は、Go1.23から追加された構文を利用している。注意として、 `slices.Collect` はMapが空だった場合にnil sliceを返す。これは初期化されていないsliceであり、空sliceとは若干挙動が異なるが、 `len` や `range` の結果は同じである。今回の問題では特に支障なく全ケースpassした。  

### 計算量
nums1の要素数をn、nums2の要素数mとし、N = n + mとすると、時間計算量はO(N)となる。
