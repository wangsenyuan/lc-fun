# 4487. Find the Mirror Exception

[Problem link](https://leetcode.cn/problems/find-the-mirror-exception/description/)

给你一个整数数组 `nums`。如果反转一个整数的数位（忽略前导零）后得到的整数不在 `nums` 中，那么这个整数就是一个“镜像例外”。

如果存在，返回镜像例外的值；否则返回 `-1`。保证 `nums` 中至多有一个不同的值是镜像例外，即使它出现多次。

## Function signature

```go
func findMirrorException(nums []int) int
```

## Examples

### Example 1

```text
Input: nums = [19,18,18,18,91]
Output: 18
```

### Example 2

```text
Input: nums = [7]
Output: -1
```

## Constraints

- `1 <= nums.length <= 100`
- `1 <= nums[i] <= 100`
- `nums` 中至多有一个不同的值是镜像例外。

## Solution

### 哈希表查找反转后的数

先用哈希表记录数组中出现过的值。再遍历数组，对每个数反复取个位，用 `rev = rev*10 + digit` 拼出反转后的数。原数末尾的零反转后变成前导零，不影响数值。

如果反转后的数不在哈希表中，就返回原数。题目保证至多有一个不同的例外值，所以找到后可以立即返回。若遍历结束仍未找到，则返回 `-1`。

设每个数最多有 `d` 位，期望时间复杂度为 `O(nd)`，额外空间为 `O(n)`。
