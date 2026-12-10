# 4130. 获得糖果需要的时间

[Problem link](https://leetcode.cn/problems/time-needed-to-receive-candy/description/)

给你两个整数 `numAdults` 和 `numChildren`。

一家糖果店有两个队列。成人队列里有 `numAdults` 个成人，而儿童队列里有 `numChildren` 个儿童，后面还跟着一个名叫 Bob 的孩子，总共有 `numChildren + 1` 个儿童。

每过 5 分钟（从时间 0 开始），糖果店会打开一袋装有 12 颗糖果的袋子，并立即将它们分发给队列最前面的人，每人分得一颗糖。每个人在收到糖果后会离开队列。

每袋糖果的分配规则如下：

- 8 颗糖果分给儿童队列，4 颗糖果分给成人队列。
- 如果任一队列的人数少于其分配的份额，多余的糖果将分配给另一个队列。

每个人在领到一颗糖果后离开队列。两条队列都为空后剩下的糖果则不再使用。

返回 Bob 收到糖果的时间（以分钟为单位）。

## Function signature

```go
func candyDistribution(numAdults int, numChildren int) int
```

## Examples

### Example 1

```text
Input: numAdults = 9, numChildren = 15
Output: 5
```

- 在 `time = 0` 时，第一袋糖果分发给了 4 个成人和 8 个儿童。
- 分发后，成人队列中还剩 5 个成人，儿童队列中在 Bob 之前还剩 7 个儿童，这使得他成为儿童队列中的第 8 个儿童。
- 在 `time = 5` 时，第二袋糖果被打开，Bob 收到了一颗糖果。因此，答案是 5。

### Example 2

```text
Input: numAdults = 6, numChildren = 16
Output: 5
```

- 在 `time = 0` 时，第一袋糖果分发给了 4 个成人和 8 个儿童。
- 分发后，成人队列中还剩 2 个成人，儿童队列中在 Bob 之前还剩 8 个儿童，这使得他成为儿童队列中的第 9 个儿童。
- 在 `time = 5` 时，第二袋糖果被打开。剩余的 2 个成人收到了糖果，留下 10 颗糖果分给儿童队列。因为 Bob 是队列中的第 9 个儿童，所以他收到了一颗糖果。因此，答案是 5。

### Example 3

```text
Input: numAdults = 7, numChildren = 3
Output: 0
```

- 在 `time = 0` 时，第一袋糖果被打开。共有 7 个成人和 4 个儿童（包括 Bob），总共 11 个人。
- 儿童队列用掉了 8 颗糖果中的 4 颗。剩余未使用的 4 颗糖果转给成人队列，使成人队列共有 8 颗糖果，足够分给全部 7 位成人。
- 每个人都领到了一颗糖果，包括 Bob。因此，答案是 0。

## Constraints

- `0 <= numAdults, numChildren <= 100`

## Solution

todo
