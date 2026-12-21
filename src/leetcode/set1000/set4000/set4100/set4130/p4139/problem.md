# 4139. 质数差的最长子序列 I

[Problem link](https://leetcode.cn/problems/longest-subsequence-with-prime-differences-i/description/)

给你一个整数数组 `nums`。

如果 `nums` 的一个子序列中每一对相邻元素在原数组中的下标差值都是一个质数，那么称它是一个好子序列。

换句话说，如果一个子序列是 `[nums[i1], nums[i2], ..., nums[ik]]`，其中 `i1 < i2 < ... < ik`，那么对于每个 `2 <= j <= k`，`ij - i(j-1)` 必须是质数。

仅包含单个元素的子序列总是被认为是好子序列。

返回 `nums` 的最长好子序列的长度。

子序列是指从另一个数组中删除一些或不删除元素，且不改变其余元素顺序而衍生出来的数组。

质数是指大于 1 的自然数，且只有 1 和它自身两个因数。

## Function signature

```go
func longestGoodSubsequence(nums []int) int
```

## Examples

### Example 1

```text
Input: nums = [5,20,11]
Output: 2
```

`nums` 的最长好子序列之一是 `[5, 11]`。选中的元素下标分别为 0 和 2。它们的下标差值为 `2 - 0 = 2`，这是一个质数。因此，答案为 2。

### Example 2

```text
Input: nums = [12,5,10,13,15,6]
Output: 3
```

`nums` 的最长好子序列之一是 `[12, 13, 6]`。选中的元素下标分别为 0、3 和 5。相邻元素之间的下标差值分别为 `3 - 0 = 3` 和 `5 - 3 = 2`，两者均为质数。因此，答案为 3。

## Constraints

- `2 <= nums.length <= 100`
- `1 <= nums[i] <= 100`

## Solution

todo
