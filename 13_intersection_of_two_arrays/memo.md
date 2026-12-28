## Step1
直感的に思いついた、Setを構築する方法。nums1のuniqueな値を取り出し、そこにnums2の値があればそれがintersectionとなる。GoにはSet型はないが、値が全てtrueのMapで表現できる。[Effective Go](https://go.dev/doc/effective_go#maps) 
最後にMapのkeyから配列を作る部分は、Go1.23から追加された構文を利用している。注意として、 `slices.Collect` はMapが空だった場合にnil sliceを返す。これは初期化されていないsliceであり、空sliceとは若干挙動が異なるが、 `len` や `range` の結果は同じである。今回の問題では特に支障なく全ケースpassした。  

### 計算量
nums1の要素数をn、nums2の要素数mとし、N = n + mとすると、時間計算量はO(N)となる。  
空間計算量は最初にmapを作った方の要素数に影響されるためO(n)。nとmの長さに偏りがある場合、短い方でmapを作った方がよい。  

## Step 1-2
レビューでいただいたやり方。最初に作るMapを、Setではなく「共通して出現するかどうか」のMapとして用いる方法。

## Step2
### ソート　 + Two Pointers
2つの配列をソートし、それぞれでPointersを走らせる。https://github.com/gracefulm/coding-practice/pull/16

2つの配列がソートされたことで、intersectionを作るためにMapを経由する必要がなく、末尾の値を見るだけで重複確認ができるというのは良いアイデアだと思った。

#### 計算量
`slices.Sort()` の時間計算量は O(n log n) とみなしてよいので、全体の時間計算量は O(n log n + m log m)。  
空間計算量は、今回の場合は最後にintersectionの配列を作っているので、nとmのうち短い方の要素数に影響されO(n)。もっと破壊的な処理を書けばO(1)も目指せそうだが、副作用が強くなると予期せぬ挙動の温床になるのであまり追求したくない。

### ソート + 二分探索
片方が極端に短いようであれば、もう片方をソートしたうえで二分探索してもよいというコメントもあった。

## Step3
Step2のやり方を反復して実装。より理解しやすくするため、forループの中ではnum1とnum2を変数に切り出した。
