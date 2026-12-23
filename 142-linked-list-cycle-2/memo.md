## step1
### 初めに思いついた解法
ほぼ[前回](https://github.com/misonikomipan/arai60/pull/1)の通り
- 連結リストを先頭から順番に辿って、探索済みかどうかを判定していく
  - 探索済みのノードを再訪した場合、そのノードをreturnする
  - 探索済みのノードを再訪することなく、連結リストの終端に到達したらnilをreturn

計算量についての見積もりも[前回](https://github.com/misonikomipan/arai60/pull/1)と同様

