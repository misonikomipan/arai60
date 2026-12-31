https://leetcode.com/problems/linked-list-cycle/

## step1
### 思いついた解法
連結リストを先頭から順番に辿って、探索済みかどうかを判定していく。
探索済みのノードを再訪することなく、連結リストの終端に到達したらFalse。それ以外はTrue。

探索済みノードの集合を管理したい。HashSet的な。
Goだとmap\[*ListNode\]bool で集合を表現できるよ〜ってeffective goに書いてた。pythonだとset()だよね。
> A set can be implemented as a map with value type bool. Set the map entry to true to put the value in the set, and then test it by simple indexing.
> https://go.dev/doc/effective_go#maps

### 計算量を見積もる
https://github.com/Yuto729/leetcode/pull/16#discussion_r2602118324

#### 時間計算量
- ノード数をnとするとO(n)
  - リストを辿る回数は高々n+1回
  - mapの参照と書き込みは平均O(1)

- 今回の問題は $n <= 10^4$ なので、計算ステップ数はおおよそ $10^4$
  - GoだとC++の4倍程遅いので、1秒間に $2.5 \times 10^7$ ステップ程度
    - 言語間の速度比較：https://benchmarksgame-team.pages.debian.net/benchmarksgame/box-plot-summary-charts.html
  - ということで、この解法はざっくり400μsくらい
    - mapの定数倍が少し重いことを考えると1msくらいかな
  
#### 空間計算量
- ノード数をnとするとO(n)
  - 最大で全ノードを map に格納するので
- mapにはポインタで格納するので、ざっくり 8bytes * 10^4 = 80KB程度必要


## step2
他者のコードを読み、思ったことを書きます。

### goのコードを読む
#### minsrd-san
https://github.com/minsrd/arai60/pull/2
- 集合を `map[T]struct{}` で表現している
  - valueが空なのでこっちの方が集合を忠実に再現できてそう
    - 自分のコードにも反映する
  - あと、boolだと1byte分余計にメモリを必要としちゃうしね
    - ↑ 1.24以降ではメモリ節約にならないらしい
      - 1.24でmapの内部実装が変わって、`map[T]struct{}`も`map[T]bool`もメモリ効率が悪化したらしい
        - 両者とも必要メモリが同じになった
        - https://zenn.dev/naoki_kuroda/articles/c225d315a3a5ae
          - 動向を追ってみると、上記記事の「3. レイアウトの完全な再設計（KKKKVVVV）」の手法が採用されていた
            - https://go-review.googlesource.com/c/go/+/711560
            - https://go-review.googlesource.com/c/go/+/820500
          - 1.27時点で`GOEXPERIMENT=mapsplitgroup` に対応していたが、まだデフォルトにはなってなかった。

#### Udomomo-san
https://github.com/Udomomo/arai60/pull/1
- fast and slow pointersと呼ばれるアルゴリズムを使って解いている
  - 1ターンに1ノードずつ進むslowポインタと2ノードずつ進むfastポインタが登場
  - fastとslowの両者がループ内に存在するノードを指しているとき、1ターンにfastとslowの距離が1ノードずつ小さくなっていく
  - この実装だと、探索済みノードの集合を保持しなくていいので省メモリ
  - 自分でも書いてみる

### go以外のコードも読む
#### kakeru125-san
https://github.com/kakeru125/arai60/pull/5/changes
- C++だと `std::unordered_set` を使うのね
  - sortedじゃなくてorderedなのか
    - sortedな方はシンプルに `std::set` だった 
      - https://cpprefjp.github.io/reference/set/set.html
    - なんでこんな命名なんだろう

### 修正
- isSeen -> seen
- seen を map[*ListNode]bool -> map[*ListNode]struct{}
- fast and slow pointers も実装してみる


## step3
反復練習
1分くらいで書ける

## step4
レビューの修正
https://github.com/misonikomipan/arai60/pull/1#discussion_r5045267939
- `for node := head; node != nil; node = node.Next` の形に変更
  - nodeのスコープがforの中に収まる
  - 初期化・終了条件・更新が1行にまとまってすっきり

