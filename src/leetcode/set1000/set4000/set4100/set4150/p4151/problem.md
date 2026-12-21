# 4151. 子数组极值比之和 IV

[Problem link](https://leetcode.cn/problems/sum-of-subarray-extremum-ratios-iv/description/)

给你一个由互不相同的整数组成的数组 `nums`。

对于一个子数组，记：

- `mx` 为该子数组的最大值
- `mn` 为该子数组的最小值

子数组的极值比定义为 `mx / mn`，其中除法结果向下取整。例如，`4 / 3 = 1`，`13 / 5 = 2`。

返回 `nums` 的所有子数组的极值比之和。

子数组是数组中一段连续且非空的元素序列。

## Function signature

```go
func extremumRatioSum(nums []int) int64
```

## Examples

### Example 1

```text
Input: nums = [2,5,3]
Output: 8
```

| 子数组 | 元素 | 最大值 | 最小值 | 极值比 |
| --- | --- | --- | --- | --- |
| nums[0..0] | [2] | 2 | 2 | 2 / 2 = 1 |
| nums[0..1] | [2, 5] | 5 | 2 | 5 / 2 = 2 |
| nums[0..2] | [2, 5, 3] | 5 | 2 | 5 / 2 = 2 |
| nums[1..1] | [5] | 5 | 5 | 5 / 5 = 1 |
| nums[1..2] | [5, 3] | 5 | 3 | 5 / 3 = 1 |
| nums[2..2] | [3] | 3 | 3 | 3 / 3 = 1 |

这 6 个子数组的极值比之和为 `1 + 2 + 2 + 1 + 1 + 1 = 8`。

### Example 2

```text
Input: nums = [2,10]
Output: 7
```

| 子数组 | 元素 | 最大值 | 最小值 | 极值比 |
| --- | --- | --- | --- | --- |
| nums[0..0] | [2] | 2 | 2 | 2 / 2 = 1 |
| nums[0..1] | [2, 10] | 10 | 2 | 10 / 2 = 5 |
| nums[1..1] | [10] | 10 | 10 | 10 / 10 = 1 |

这 3 个子数组的极值比之和为 `1 + 5 + 1 = 7`。

### Example 3

```text
Input: nums = [1]
Output: 1
```

唯一的子数组是 `[1]`，其极值比为 `1 / 1 = 1`。因此，答案为 1。

## Constraints

- `1 <= nums.length <= 10^5`
- `1 <= nums[i] <= 10^5`
- `nums` 中的所有整数互不相同

## Solution

todo
