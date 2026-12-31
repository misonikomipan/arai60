## step1
### 初めに思いついた解法
入力がsorted listであることを利用する。
- headからi番目までのnodeが重複除去できているとき、i番目のnodeと同じValのnodeは、i+1番目から連続してしか存在しない
- よって、現在のnodeと次のnodeだけを比べればよい

listを前から順番に見ていく。
- 現在のnodeと次のnodeの値が等しければ、次のnodeを除去して、次の次のnodeにつなぎ替える
- 値が異なれば、i+1番目まで重複除去できたことになるので、現在のnodeを1つ進める

### 計算量を見積もる
https://github.com/Yuto729/leetcode/pull/16#discussion_r2602118324

#### 時間計算量
- 1回の操作でnodeを1つ消すか1つ進むかを行うので、ループ回数は高々sorted listの要素数
  - O(n)

#### 空間計算量
- 現在のnodeのポインタだけ持っていればよいのでO(1)



