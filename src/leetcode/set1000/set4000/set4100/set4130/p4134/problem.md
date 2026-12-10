# 4134. K 步数组仿真

[Problem link](https://leetcode.cn/problems/k-step-array-simulation/description/)

给你一个长度为 `n` 的整数数组 `nums` 和一个整数 `k`。

初始时，`updated` 是 `nums` 的一个副本。

每一步都根据 `nums` 修改 `updated`。对于每个下标 `i`，分别应用以下规则：

- 如果 `i > 0` 且 `nums[i] > nums[i - 1]`，则将 `updated[i]` 加 1。
- 如果 `i < n - 1` 且 `nums[i] <= nums[i + 1]`，则将 `updated[i]` 减 1。

所有更新都同时进行，每一处的变化都仅根据当前数组 `nums` 中的值确定。

计算出当前步骤的 `updated` 数组后，令 `nums = updated`，供下一步使用。

返回恰好执行 `k` 步后的 `nums`。

## Function signature

```go
func simulateArray(nums []int, k int) []int
```

## Examples

### Example 1

```text
Input: nums = [3,1,2,4,2], k = 1
Output: [3,0,2,5,2]
```

初始时，`updated = nums = [3, 1, 2, 4, 2]`。第 1 步的更新如下：

| i | nums[i] | nums[i] > nums[i - 1] | nums[i] <= nums[i + 1] | 变化量 | updated[i] |
| --- | --- | --- | --- | --- | --- |
| 0 | 3 | 无左侧相邻元素 | False | 0 | 3 |
| 1 | 1 | False | True | -1 | 0 |
| 2 | 2 | True | True | (+1) + (-1) = 0 | 2 |
| 3 | 4 | True | False | +1 | 5 |
| 4 | 2 | False | 无右侧相邻元素 | 0 | 2 |

第 1 步结束后，`nums = updated = [3, 0, 2, 5, 2]`。由于 `k = 1`，返回 `[3, 0, 2, 5, 2]`。

### Example 2

```text
Input: nums = [1,1,2,2], k = 2
Output: [-1,-1,2,2]
```

初始时，`updated = nums = [1, 1, 2, 2]`。第 1 步结束后，`nums = [0, 0, 2, 2]`。第 2 步结束后，`nums = [-1, -1, 2, 2]`。由于 `k = 2`，返回 `[-1, -1, 2, 2]`。

## Constraints

- `2 <= n == nums.length <= 100`
- `1 <= nums[i] <= 100`
- `1 <= k <= 100`

## Solution

todo
