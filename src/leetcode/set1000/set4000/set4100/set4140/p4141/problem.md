# 4141. 质数差的最长子序列 II

[Problem link](https://leetcode.cn/problems/longest-subsequence-with-prime-differences-ii/description/)

给你一个整数数组 `nums`。

如果 `nums` 的一个子序列中每一对相邻元素之间的绝对差值都是一个质数，那么称它为好的。

换句话说，如果一个子序列是 `[nums[i1], nums[i2], ..., nums[ik]]`，其中 `i1 < i2 < ... < ik`，那么对于每个 `2 <= j <= k`，`abs(nums[ij] - nums[i(j-1)])` 必须是质数。

仅包含单个元素的子序列总是被认为是好子序列。

返回 `nums` 的最长好子序列的长度。

子序列是指从另一个数组中删除一些或不删除元素，且不改变其余元素顺序而衍生出来的数组。

质数是指大于 1 的自然数，且只有 1 和它自身两个因数。

`abs(x - y)` 表示 `x` 与 `y` 之间的绝对差值。

## Function signature

```go
func longestGoodSubsequence(nums []int) int
```

## Examples

### Example 1

```text
Input: nums = [1,4,6,10]
Output: 3
```

`nums` 的最长好子序列之一是 `[1, 4, 6]`。相邻元素之间的绝对差值分别为 `abs(4 - 1) = 3` 和 `abs(6 - 4) = 2`。3 和 2 都是质数。因此，答案为 3。

### Example 2

```text
Input: nums = [1,4,10,9,6]
Output: 4
```

`nums` 的最长好子序列之一是 `[1, 4, 9, 6]`。相邻元素之间的绝对差值分别为 `abs(4 - 1) = 3`、`abs(9 - 4) = 5` 和 `abs(6 - 9) = 3`。它们全部都是质数。因此，答案为 4。

## Constraints

- `2 <= nums.length <= 1000`
- `1 <= nums[i] <= 10^7`

## Solution

todo
