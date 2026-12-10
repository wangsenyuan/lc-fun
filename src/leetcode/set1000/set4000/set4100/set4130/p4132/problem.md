# 4132. 重新排列有效前缀和

[Problem link](https://leetcode.cn/problems/valid-prefix-sum-rearrangement/description/)

给你一个整数数组 `nums` 和一个整数 `k`。

如果 `nums` 的某个重新排列中，没有任何一个前缀和等于 `k`，则称该重新排列是有效的。

返回 `nums` 的任意一个有效重新排列。如果不存在有效的重新排列，则返回一个空数组。

数组的前缀是指从数组开头开始并延伸到数组中任意位置的子数组。

子数组是数组中连续的非空元素序列。

## Function signature

```go
func rearrangeArray(nums []int, k int64) []int
```

## Examples

### Example 1

```text
Input: nums = [3,1,4,2], k = 5
Output: [1,2,3,4]
```

- `nums` 的有效重新排列之一是 `[1, 2, 3, 4]`。
- 该排列的前缀和分别是 1、3、6 和 10，其中没有一个等于 `k = 5`。

### Example 2

```text
Input: nums = [1,2,3], k = 6
Output: []
```

- `nums` 的所有元素之和为 6，因此无论如何重新排列，整个数组的前缀和始终为 6。
- 因此，不存在有效的重新排列，答案为空数组。

## Constraints

- `1 <= nums.length <= 10^5`
- `1 <= nums[i] <= 10^9`
- `1 <= k <= 10^14`

## Solution

todo
