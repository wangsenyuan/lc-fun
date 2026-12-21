# 4149. 子数组极值比之和 III

[Problem link](https://leetcode.cn/problems/sum-of-subarray-extremum-ratios-iii/description/)

给你一个整数数组 `nums`。

对于一个子数组，记：

- `mn` 为该子数组的最小值
- `mx` 为该子数组的最大值

子数组的极值比定义为 `mn / mx`，其中除法结果向下取整。例如，`2 / 5 = 0`，`4 / 4 = 1`。

返回 `nums` 的所有子数组的极值比之和。

子数组是数组中一段连续且非空的元素序列。

## Function signature

```go
func extremumRatioSum(nums []int) int64
```

## Examples

### Example 1

```text
Input: nums = [2,2,5]
Output: 4
```

| 子数组 | 元素 | 最小值 | 最大值 | 极值比 |
| --- | --- | --- | --- | --- |
| nums[0..0] | [2] | 2 | 2 | 2 / 2 = 1 |
| nums[0..1] | [2, 2] | 2 | 2 | 2 / 2 = 1 |
| nums[0..2] | [2, 2, 5] | 2 | 5 | 2 / 5 = 0 |
| nums[1..1] | [2] | 2 | 2 | 2 / 2 = 1 |
| nums[1..2] | [2, 5] | 2 | 5 | 2 / 5 = 0 |
| nums[2..2] | [5] | 5 | 5 | 5 / 5 = 1 |

这 6 个子数组的极值比之和为 `1 + 1 + 0 + 1 + 0 + 1 = 4`。

### Example 2

```text
Input: nums = [4,8]
Output: 2
```

| 子数组 | 元素 | 最小值 | 最大值 | 极值比 |
| --- | --- | --- | --- | --- |
| nums[0..0] | [4] | 4 | 4 | 4 / 4 = 1 |
| nums[0..1] | [4, 8] | 4 | 8 | 4 / 8 = 0 |
| nums[1..1] | [8] | 8 | 8 | 8 / 8 = 1 |

这 3 个子数组的极值比之和为 `1 + 0 + 1 = 2`。

### Example 3

```text
Input: nums = [1]
Output: 1
```

唯一的子数组是 `[1]`，其极值比为 `1 / 1 = 1`。因此，答案为 1。

## Constraints

- `1 <= nums.length <= 10^5`
- `1 <= nums[i] <= 10^9`

## Solution

todo
