# 4146. 切换和衰减惩罚下的最大得分 I

[Problem link](https://leetcode.cn/problems/maximum-score-with-switching-and-decay-penalties-i/description/)

给你一个大小为 `n x 3` 的二维整数数组 `events`，一个 `3 x 3` 的整数矩阵 `transitionCost`，以及一个长度为 3 的整数数组 `decay`。

一共有 `n` 个时间步骤，编号为 0 到 `n - 1`。在每一个步骤中，你恰好处于 3 个状态中的一个，分别标记为 0、1 和 2。在步骤 `i` 处于状态 `s` 可以获得 `events[i][s]` 分。

步骤 0 的状态由你自由选择，且不需要支付任何代价。

对于从 1 到 `n - 1` 的每个步骤 `i`，设 `prev` 为步骤 `i - 1` 的状态，`cur` 为步骤 `i` 的状态。你必须在步骤 `i` 支付恰好一种惩罚：

- 如果 `cur != prev`，你需要支付 `transitionCost[prev][cur]`。
- 如果 `cur == prev`，你需要支付 `decay[cur] * k`，其中 `k` 是满足步骤 `i - k` 到步骤 `i - 1` 全部处于状态 `cur` 的最大整数。

你的得分是获得的所有分数减去支付的所有惩罚的总和。

返回你能获得的最大得分。

`transitionCost` 不一定是对称的。

## Function signature

```go
func maxScore(events [][]int, transitionCost [][]int, decay []int) int64
```

## Examples

### Example 1

```text
Input: events = [[9,2,1],[8,3,1],[2,7,1],[9,2,1]], transitionCost = [[0,1,6],[1,0,6],[6,6,0]], decay = [4,1,1]
Output: 27
```

选择状态 `[0, 0, 1, 0]`。

| 步骤 | 状态 | 得分 | 惩罚 | 累积得分 |
| --- | --- | --- | --- | --- |
| 0 | 0 | 9 | 0（免费） | 9 |
| 1 | 0 | 8 | 4（保持，k = 1） | 13 |
| 2 | 1 | 7 | 1（切换） | 19 |
| 3 | 0 | 9 | 1（切换） | 27 |

因此，答案是 27。

### Example 2

```text
Input: events = [[5,1,1],[1,8,1],[5,1,1]], transitionCost = [[0,2,9],[9,0,9],[9,9,0]], decay = [1,1,1]
Output: 11
```

选择状态 `[0, 1, 1]`。

| 步骤 | 状态 | 得分 | 惩罚 | 累积得分 |
| --- | --- | --- | --- | --- |
| 0 | 0 | 5 | 0（免费） | 5 |
| 1 | 1 | 8 | 2（切换） | 11 |
| 2 | 1 | 1 | 1（保持，k = 1） | 11 |

因此，答案是 11。

### Example 3

```text
Input: events = [[6,2,1],[6,2,1],[6,2,1]], transitionCost = [[0,9,9],[9,0,9],[9,9,0]], decay = [1,1,1]
Output: 15
```

选择状态 `[0, 0, 0]`。

| 步骤 | 状态 | 得分 | 惩罚 | 累积得分 |
| --- | --- | --- | --- | --- |
| 0 | 0 | 6 | 0（免费） | 6 |
| 1 | 0 | 6 | 1（保持，k = 1） | 11 |
| 2 | 0 | 6 | 2（保持，k = 2） | 15 |

因此，答案是 15。

### Example 4

```text
Input: events = [[-1,-4,-4],[-1,-4,-4]], transitionCost = [[0,5,5],[5,0,5],[5,5,0]], decay = [3,3,3]
Output: -5
```

选择状态 `[0, 0]`。

| 步骤 | 状态 | 得分 | 惩罚 | 累积得分 |
| --- | --- | --- | --- | --- |
| 0 | 0 | -1 | 0（免费） | -1 |
| 1 | 0 | -1 | 3（保持，k = 1） | -5 |

因此，答案是 -5。

## Constraints

- `1 <= n == events.length <= 1000`
- `events[i].length == 3`
- `-10^5 <= events[i][j] <= 10^5`
- `transitionCost.length == transitionCost[u].length == 3`
- `0 <= transitionCost[u][v] <= 10^9`
- `transitionCost[u][u] == 0`
- `decay.length == 3`
- `0 <= decay[s] <= 10^5`

## Solution

todo
