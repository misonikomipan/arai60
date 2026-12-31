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


## step2
### 自分でリファクタ
「i番目のnodeと同じValのnodeは、i+1番目から連続してしか存在しない」という条件があるので、以下のif文はfor文で書き直せる。こうすることでelseでやっていたnodeを次に進める作業を外側のfor文に含めることができて、シンプルになる。
```go
if node.Next != nil && node.Val == node.Next.Val {
  node.Next = node.Next.Next
}
```
↓
```go
for node.Next != nil && node.Val == node.Next.Val {
  node.Next = node.Next.Next
}
```

### 他の人のコードを読む
#### rimokem-san
https://github.com/rimokem/arai60/pull/3
- 自分とは逆に、二重ループから一重ループに書き直していた
  - 多重ループになっていない方が読みやすいとのこと
- 自分は二重ループの方が好み
  - 同じ値のnodeは連続しているという考え方がそのまま表現できているので

#### minsrd-san
https://github.com/minsrd/arai60/pull/4
- `head == nil` を先に早期リターンすれば、ループの条件が分かりやすくなるという話があった
- 再帰でも解けることを確認していた
  - stackを使うので空間計算量はO(n)

#### kakeru125-san
https://github.com/kakeru125/arai60/pull/7
- 外したnodeを `delete` している
  - GoだとGCが解放してくれる
  - 解放してよいかは、ListNodeの所有権の約束次第
    - 業務でrustを書くので、ここは自分も意識すべき
 

## step3 
3回書く。1分程度でかける。
