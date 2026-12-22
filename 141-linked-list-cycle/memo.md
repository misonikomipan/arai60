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


