# 4150. 统计好数组的数目

[Problem link](https://leetcode.cn/problems/count-good-arrays/description/)

给你一个长度为 `n` 的整数数组 `nums`。

将每个 `nums[i]` 替换为区间 `[1, nums[i]]`（含两端）内的任意整数。

如果一个数组中任意一对相邻元素的绝对差都至多为 1，则称该数组为好数组。长度为 1 的数组一定是好数组。

返回可以得到的不同好数组的数目。

由于答案可能很大，请返回答案对 `10^9 + 7` 取模的结果。

## Function signature

```go
func countGoodArrays(nums []int) int
```

## Examples

### Example 1

```text
Input: nums = [1,100,3]
Output: 5
```

好数组有 `[1, 1, 1]`、`[1, 1, 2]`、`[1, 2, 1]`、`[1, 2, 2]` 和 `[1, 2, 3]`。因此，答案为 5。

### Example 2

```text
Input: nums = [100,1,2]
Output: 4
```

好数组有 `[1, 1, 1]`、`[1, 1, 2]`、`[2, 1, 1]` 和 `[2, 1, 2]`。因此，答案为 4。

### Example 3

```text
Input: nums = [2,100,2]
Output: 9
```

好数组有 `[1, 1, 1]`、`[1, 1, 2]`、`[1, 2, 1]`、`[1, 2, 2]`、`[2, 1, 1]`、`[2, 1, 2]`、`[2, 2, 1]`、`[2, 2, 2]` 和 `[2, 3, 2]`。因此，答案为 9。

## Constraints

- `1 <= n == nums.length <= 10^5`
- `1 <= nums[i] <= 100`

## Solution

todo
