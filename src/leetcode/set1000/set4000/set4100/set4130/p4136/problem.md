# 4136. 使数组变为回文数组的最少操作次数

[Problem link](https://leetcode.cn/problems/minimum-operations-to-make-array-palindromic/description/)

给你一个整数数组 `nums`。

你可以执行下述操作任意次（包括零次）：

- 选择两个整数 `x` 和 `y`，将 `nums` 中所有值为 `x` 的元素替换为 `y`。

返回将 `nums` 变成回文数组所需的最少操作次数。

如果一个数组从左到右和从右到左读取的结果相同，则称它为回文数组。

## Function signature

```go
func minOperations(nums []int) int
```

## Examples

### Example 1

```text
Input: nums = [1,2,3,3,1,4]
Output: 2
```

以下是一种将 `nums` 变成回文数组的操作序列：

- 选择 `x = 1` 和 `y = 4`，将 `nums` 变为 `[4, 2, 3, 3, 4, 4]`。
- 选择 `x = 2` 和 `y = 4`，将 `nums` 变为 `[4, 4, 3, 3, 4, 4]`，这是一个回文数组。

### Example 2

```text
Input: nums = [1,2,3,4,5]
Output: 2
```

以下是一种将 `nums` 变成回文数组的操作序列：

- 选择 `x = 1` 和 `y = 5`，将 `nums` 变为 `[5, 2, 3, 4, 5]`。
- 选择 `x = 4` 和 `y = 2`，将 `nums` 变为 `[5, 2, 3, 2, 5]`，这是一个回文数组。

### Example 3

```text
Input: nums = [3,4,3]
Output: 0
```

`nums` 已经是一个回文数组。

## Constraints

- `1 <= nums.length <= 10^5`
- `1 <= nums[i] <= 10^9`

## Solution

todo
