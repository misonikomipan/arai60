## step1
### 初めに思いついた解法
ほぼ[前回](https://github.com/misonikomipan/arai60/pull/1)の通り
- 連結リストを先頭から順番に辿って、探索済みかどうかを判定していく
  - 探索済みのノードを再訪した場合、そのノードをreturnする
  - 探索済みのノードを再訪することなく、連結リストの終端に到達したらnilをreturn

計算量についての見積もりも[前回](https://github.com/misonikomipan/arai60/pull/1)と同様

## step2 
### Floyd法で解く方法が5分で思いつかなかったので調べる
- Floyd法でfastとslowを衝突させるまで動かす
- ポインタを先頭と衝突点に置き、両方を1nodeずつ進める
  - 2つのポインタがはじめて衝突したnodeがcycleの入口

証明してみる。
衝突までにfastおよびslowが進んだ距離はそれぞれ以下のとおり。
```
slowDistance = headToCycleStart + slowCycleLaps * cycleLength + cycleStartToCollision
fastDistance = headToCycleStart + fastCycleLaps * cycleLength + cycleStartToCollision

fastとslowの速さの関係から、
fastDistance =  2 * slowDistance
⇔ (fastCycleLaps - 2 * slowCycleLaps) * cycleLength
= headToCycleStart + cycleStartToCollision

∴ headToCycleStart ≡ -cycleStartToCollision ≡ collisionToCycleStart  (mod cycleLength)
```
先頭からのポインタは入口に着くまでcycleの外にいるので、それより前に衝突することはない。
したがって、ポインタを先頭と衝突点に1つずつ置き、両方を1nodeずつ進めると、はじめて衝突したnodeがcycleの入口になることがわかる。
てかslowCycleLapsは高々1か。slowとfastの距離がループ長より大きくなることはないので。
解法が正しいことは示せたが、解法を自力で思いつくのは厳しいなぁと思った。

### 他の人のコードを読んでみる
- minsrd-san: https://github.com/minsrd/arai60/pull/3
- Udomomo-san: https://github.com/Udomomo/arai60/pull/2
- rimokem-san: https://github.com/rimokem/arai60/pull/2

map を使う解法は前回とほぼ同じで、特に気になる点はなかった。
衝突を探す処理を関数に切り出すかどうかで読みやすさが変わるなという印象。ここの感性は一致してそう。

