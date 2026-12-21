# 4140. 统计数位和相等且满足下标间距的数对

[Problem link](https://leetcode.cn/problems/count-pairs-with-equal-digit-sum-and-index-gap/description/)

给你一个长度为 `n` 的整数数组 `nums` 和一个整数 `d`。

如果下标对 `(i, j)` 满足以下条件，则称它是有效下标对：

- `0 <= i < j < n`
- `j - i >= d`
- `nums[i]` 和 `nums[j]` 的数位和相等

返回有效下标对的数量。

## Function signature

```go
func countPairs(nums []int, d int) int64
```

## Examples

### Example 1

```text
Input: nums = [12,21,30,3], d = 1
Output: 6
```

`nums` 中各元素的数位和依次为 `[3, 3, 3, 3]`。如果下标对 `(i, j)` 对应的两个元素的数位和相等，且 `j - i >= 1`，则该下标对是有效下标对。

有效下标对如下：

- 当 `i = 0` 时，有 `(0, 1)`、`(0, 2)`、`(0, 3)`
- 当 `i = 1` 时，有 `(1, 2)`、`(1, 3)`
- 当 `i = 2` 时，有 `(2, 3)`

因此，答案为 6。

### Example 2

```text
Input: nums = [13,23,5,31], d = 2
Output: 1
```

`nums` 中各元素的数位和依次为 `[4, 5, 5, 4]`。唯一有效下标对是 `(0, 3)`。因此，答案为 1。

### Example 3

```text
Input: nums = [5], d = 1
Output: 0
```

由于数组中只有一个元素，不存在满足 `0 <= i < j < n` 的下标对 `(i, j)`。因此，答案为 0。

## Constraints

- `1 <= n == nums.length <= 10^5`
- `1 <= nums[i] <= 10^9`
- `1 <= d <= n`

## Solution

todo
