# 4466. Weighted Range Sum Queries

[Problem link](https://leetcode.cn/problems/weighted-range-sum-queries/description/)

给你一个长度为 `n` 的整数数组 `nums` 和一个二维整数数组 `queries`。按顺序处理查询：

- `[1, idx, val]`：将 `nums[idx]` 更新为 `val`。
- `[2, l, r]`：计算区间 `[l, r]` 的加权和：
  `nums[l] + 2 * nums[l+1] + ... + (r-l+1) * nums[r]`。

返回所有类型 2 查询的结果，顺序与查询顺序一致。

## Function signature

```go
func rangeWeightedSum(nums []int, queries [][]int) []int64
```

## Examples

### Example 1

```text
Input: nums = [1,2,3,4,5], queries = [[2,0,2],[1,2,6],[2,1,3],[2,3,4]]
Output: [14,26,14]
```

### Example 2

```text
Input: nums = [10,20], queries = [[1,0,5],[1,1,15]]
Output: []
```

### Example 3

```text
Input: nums = [2,3,3,6], queries = [[2,0,3],[2,3,3],[1,3,4],[2,0,3],[2,1,3]]
Output: [41,6,33,21]
```

## Constraints

- `1 <= nums.length <= 10^5`
- `1 <= nums[i] <= 10^5`
- `1 <= queries.length <= 10^5`
- Each query is either `[1, idx, val]` or `[2, l, r]`.
- `0 <= idx <= n - 1`
- `1 <= val <= 10^5`
- `0 <= l <= r <= n - 1`

## Solution

### 线段树维护两个区间和

查询闭区间 `[l,r]` 时，下标 `i` 的权重是 `i-l+1 = (i+1)-l`。因此，线段树的每个节点只需维护两个值：

- `S1 = Σ nums[i]`；
- `S2 = Σ (i+1) * nums[i]`。

合并子节点时分别相加。查询时取半开区间 `[l,r+1)` 的 `S1`、`S2`，答案就是 `S2 - l*S1`。单点更新时，重算对应叶子的两个值，再沿路径向上合并。

建树用时 `O(n)`，每次更新或查询用时 `O(log n)`。不计返回结果，额外空间为 `O(n)`。
