# 4423. Maximum Billboard Revenue

[Problem link](https://leetcode.cn/problems/maximum-billboard-revenue/description/)

给你一个严格递增的整数数组 `positions`，其中 `positions[i]` 表示城市 `i` 在线上的位置；以及一个整数数组 `revenue`，其中 `revenue[i]` 表示在该城市建造普通广告牌可获得的收益。

你还会得到整数 `gap` 和 `boost`。每个城市最多建造一个广告牌，任意两个广告牌之间的距离至少为 `gap`。最多可以将一个广告牌建成数字广告牌：它的收益为 `boost * revenue[i]`，且它与其他所有广告牌的距离必须至少为 `2 * gap`。

返回可获得的最大总收益。

## Function signature

```go
func maxRevenue(positions []int, revenue []int, gap int, boost int) int64
```

## Examples

### Example 1

```text
Input: positions = [1,5,9], revenue = [2,3,4], gap = 4, boost = 2
Output: 10
```

### Example 2

```text
Input: positions = [1,3,5], revenue = [2,6,3], gap = 2, boost = 2
Output: 12
```

### Example 3

```text
Input: positions = [1,3,5], revenue = [2,3,2], gap = 2, boost = 2
Output: 7
```

## Constraints

- `1 <= positions.length == revenue.length <= 10^5`
- `1 <= positions[i], revenue[i] <= 10^5`
- `1 <= gap, boost <= 10^5`
- `positions` is sorted in strictly increasing order.

## Solution

### 前后缀动态规划 + 双指针

先只考虑普通广告牌。令 `dp[i]` 表示城市 `0..i` 能获得的最大收益。若不选城市 `i`，收益为 `dp[i-1]`；若选它，收益为 `revenue[i] + dp[j]`，其中 `j` 是左侧与它距离至少为 `gap` 的最后一个城市。没有合法的 `j` 时，前缀收益记为 0。城市位置有序，`j` 只会向右移动，所以一次扫描即可求出所有前缀最优值。反向做同样的计算，得到后缀最优值。

然后枚举数字广告牌所在城市 `i`。用两个单调指针找到左侧最靠右、右侧最靠左且距它至少 `2*gap` 的城市。左右两侧分别取对应的前缀和后缀最优值，再加上 `boost * revenue[i]`。左右两侧任意一对广告牌的距离都至少为 `4*gap`，因此两侧可以独立取最优。最后与不建数字广告牌的最优值取最大。

动态规划和枚举共用 `O(n)` 时间、`O(n)` 额外空间。当前实现还做了排序；若省去这一步（题目已保证位置严格递增），整个算法为 `O(n)` 时间。
