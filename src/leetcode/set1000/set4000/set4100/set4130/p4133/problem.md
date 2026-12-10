# 4133. 最长镜像子序列

[Problem link](https://leetcode.cn/problems/longest-mirror-subsequence/description/)

给你一个整数数组 `nums`。

如果一个非空子序列的前半部分之和等于其后半部分之和，则称其为镜像子序列。

对于长度为奇数的子序列，在比较两部分之和时忽略正中间的元素。特别地，长度为 1 的子序列始终是镜像子序列。

返回一个整数，表示 `nums` 中最长镜像子序列的长度。

子序列是指从另一个数组中删除一些或不删除元素，且不改变剩余元素顺序所得到的新数组。

## Function signature

```go
func longestMirrorSubsequence(nums []int) int
```

## Examples

### Example 1

```text
Input: nums = [4,-5,9,2,3,-4]
Output: 5
```

- 其中一个最长镜像子序列是 `[4, -5, 9, 3, -4]`。
- 它的前半部分是 `[4, -5]`，和为 `4 + (-5) = -1`。
- 中间元素 9 被忽略。
- 它的后半部分是 `[3, -4]`，和为 `3 + (-4) = -1`。
- 因此，该子序列是一个长度为 5 的镜像子序列。

### Example 2

```text
Input: nums = [1,2,1,2]
Output: 4
```

- 整个数组就是一个镜像子序列。
- 它的前半部分是 `[1, 2]`，和为 `1 + 2 = 3`。
- 它的后半部分是 `[1, 2]`，和为 `1 + 2 = 3`。
- 由于两部分之和相等，所以答案是 4。

### Example 3

```text
Input: nums = [1,2,3]
Output: 1
```

不存在长度为 2 或 3 的镜像子序列，因此答案是 1。

## Constraints

- `1 <= nums.length <= 50`
- `-20 <= nums[i] <= 20`

## Solution

todo
