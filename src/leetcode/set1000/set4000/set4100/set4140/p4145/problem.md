# 4145. 统计恰好两端等值子数组数目

[Problem link](https://leetcode.cn/problems/count-subarrays-with-exactly-two-equal-endpoints/description/)

给你一个整数数组 `nums`。

如果一个子数组的第一个元素和最后一个元素相等，且该值在子数组中恰好出现两次，则称该子数组为有效的。

返回 `nums` 中有效子数组的数量。

子数组是数组中连续且非空的元素序列。

## Function signature

```go
func countSubarrays(nums []int) int
```

## Examples

### Example 1

```text
Input: nums = [1,2,1,2,1]
Output: 3
```

子数组 `nums[0..2] = [1, 2, 1]`、`nums[1..3] = [2, 1, 2]`，以及 `nums[2..4] = [1, 2, 1]` 是有效子数组。

### Example 2

```text
Input: nums = [2,2,2]
Output: 2
```

子数组 `nums[0..1] = [2, 2]` 以及 `nums[1..2] = [2, 2]` 是有效子数组。

### Example 3

```text
Input: nums = [1,2,3]
Output: 0
```

不存在有效子数组。

## Constraints

- `1 <= nums.length <= 10^5`
- `1 <= nums[i] <= 10^9`

## Solution

todo
