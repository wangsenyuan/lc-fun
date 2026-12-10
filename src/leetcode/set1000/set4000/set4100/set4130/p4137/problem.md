# 4137. 通过反转前缀对数组排序 II

[Problem link](https://leetcode.cn/problems/sort-array-using-prefix-reversals-ii/description/)

给你一个长度为 `n` 的整数数组 `nums`，其中 `nums` 是区间 `[0, n - 1]` 内所有整数的一个排列。

另给你两个长度相同的整数数组 `pre` 和 `cost`。

每次操作，选择一个下标 `i`，反转 `nums` 的前 `pre[i]` 个元素，代价为 `cost[i]`。你可以执行任意次操作。

例如，反转 `[3, 0, 2, 1]` 的前 3 个元素，得到 `[2, 0, 3, 1]`。

返回将数组按升序排列所需的最小总代价。如果无法对数组完成排序，则返回 -1。

数组的前缀由其前 `x` 个元素组成，其中 `1 <= x <= n`。

排列是将一个数组的所有元素重新排列后得到的序列。

## Function signature

```go
func sortArray(nums []int, pre []int, cost []int) int
```

## Examples

### Example 1

```text
Input: nums = [3,2,0,1], pre = [2,3,4], cost = [2,3,7]
Output: 9
```

- 反转前 `pre[2] = 4` 个元素，代价为 `cost[2] = 7`，得到 `nums = [1, 0, 2, 3]`。
- 反转前 `pre[0] = 2` 个元素，代价为 `cost[0] = 2`，得到 `nums = [0, 1, 2, 3]`。
- 总代价为 `7 + 2 = 9`。

### Example 2

```text
Input: nums = [2,1,0], pre = [2,1], cost = [5,8]
Output: -1
```

使用给定的前缀长度无法完成排序，因此答案为 -1。

### Example 3

```text
Input: nums = [0,1,3,2], pre = [2,3,4], cost = [1,1,9]
Output: 12
```

- 反转前 `pre[1] = 3` 个元素，代价为 `cost[1] = 1`，得到 `nums = [3, 1, 0, 2]`。
- 反转前 `pre[2] = 4` 个元素，代价为 `cost[2] = 9`，得到 `nums = [2, 0, 1, 3]`。
- 反转前 `pre[1] = 3` 个元素，代价为 `cost[1] = 1`，得到 `nums = [1, 0, 2, 3]`。
- 反转前 `pre[0] = 2` 个元素，代价为 `cost[0] = 1`，得到 `nums = [0, 1, 2, 3]`。
- 总代价为 `1 + 9 + 1 + 1 = 12`。

## Constraints

- `1 <= n == nums.length <= 8`
- `0 <= nums[i] <= n - 1`
- `1 <= pre.length == cost.length <= n`
- `1 <= pre[i] <= n`
- `1 <= cost[i] <= 10^5`
- `nums` 是从 0 到 `n - 1` 的所有整数的一个排列
- `pre` 中的整数互不相同

## Solution

todo
