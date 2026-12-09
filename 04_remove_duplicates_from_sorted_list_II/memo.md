## Step 1
LinkedListを走査して一度のみ出現した値を配列に記録し、その後逆順に辿ってNodeを生成しつつpointerをつなげていく実装。  
時間計算量はO(n)、空間計算量は最悪でO(n) (全ての値がdistinctだった場合)。より正確には、新しいListNodeインスタンスを1つずつ作っているため、要素数をnとすると最悪で2nのメモリが必要。  

## Step 2
他の言語でのSolutionを参考にした実装。DistinctなNodeと、現在走査中のNodeの2つのpointerを持つ。走査中は、次のNodeと値が同じだった場合、値が変わるまでforループの中のforループでskipする。これにより、外側のforループは新しい値になった時にのみ実行される。  
また、最初にdummy Nodeを用意しておくことで、最終的にheadを返すときに `dummy.Next` で返せるテクニックは便利。  
ただし、~~元のLinkedListのpointerをそのまま使っているため、最後に終端のpointerを明示的にnilにしなければならず、Step 1に比べると副作用への対応を強いられる点が大きい。~~ この点は、重複した値をskipする際も、Nextのpointerだけを更新し続けることで解決した。[コメント](https://github.com/Udomomo/arai60/pull/4#discussion_r4853792611)
