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

todo
