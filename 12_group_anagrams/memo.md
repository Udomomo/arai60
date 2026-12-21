## Step 1
当初は文字ごとのカウントを格納したMapオブジェクト自体をキーとしたMapを作ろうとしたが、GoではMapは同値比較することができなかった。[Goの比較可能性](https://qiita.com/tenntenn/items/e15cc0c54b3bbfddb04e#%E6%AF%94%E8%BC%83%E3%81%A7%E3%81%8D%E3%81%AA%E3%81%84%E5%9E%8B)

そこで、やむを得ずstrs内のstrごとに文字コードでソートを行い、ソート済みの文字列をキーとしたMapを作る方針とした。最後に返す[][]string型をそのまま作れるよう、Mapではこの入れ子配列のindexを値として持つようにした。  

### 計算量
Goのslices.Sortは、ソート対象であるsliceの長さによって様々なソートアルゴリズムを利用する。仕様として保証されているわけではないが、最悪時間計算量は概ね O(n log n)と言われている。[Go標準のソート・アルゴリズム](https://zenn.dev/spiegel/articles/20200926-standard-sort-package-by-golang). 
これをstrsのn個の要素に対して行うので、全体の最悪時間計算量は O(n log n)。  
