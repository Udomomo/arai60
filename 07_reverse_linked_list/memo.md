## Step 1
Stackを使う。まずLinkedListの値をStackにPushし、それをPopして取り出すことで逆順にできる。Pointerの扱いが面倒だったので、ValueだけをStackに入れて新しいListNodeインスタンスを作る方針にした。
これはPushとPopそれぞれでループを回しており、iterativeな実装にあたる。  

## Step 2
再帰を利用した実装。あるListNodeをpushする部分とpopする部分を一つの関数とし、再帰呼び出しがネストしていく構成。Pushする回数とPopする回数は同じになるので、再帰関数に渡したListNodeがnilでないかのみを確認すればよく、stack.IsEmpty()を明示的に確認する必要はない。  
今回は最大5,000ノードなのでStackOverFlowの心配はないが、ノード数が多ければiterativeな実装を選択すべき。 

## Step 3
レビューでさらに簡単な解法があると指摘されて追加したもの。  
arai60ではStackに分類されていた本問だが、単純にNodeのpointerをひとつ前のNodeに張り替えていくループを書くだけでも解ける。Stackを使わないので、空間計算量がO(1)で済む。
