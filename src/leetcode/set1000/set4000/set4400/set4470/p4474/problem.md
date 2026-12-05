# 4474. Count Valid K-Distance Strings

[Problem link](https://leetcode.cn/problems/count-valid-k-distance-strings/description/)

给你两个整数 `n` 和 `k`。长度为 `n`、由小写英文字母组成的字符串 `s` 是有效的，当且仅当对于每个 `0 <= i < n-k`，都有 `s[i] != s[i+k]`。

返回长度为 `n` 的有效字符串数量，对 `10^9 + 7` 取模。

## Function signature

```go
func countValidStrings(n int, k int) int
```

## Examples

### Example 1

```text
Input: n = 3, k = 1
Output: 16250
```

### Example 2

```text
Input: n = 3, k = 2
Output: 16900
```

## Constraints

- `2 <= n <= 10^5`
- `1 <= k < n`

## Solution

### 按下标对 k 取模分组

所有相距恰好为 `k` 的位置都在同一个余数组。每组按下标递增排成一条链，题目的限制恰好是链上相邻的两个字符不同；不同组之间没有限制。

每条链的首字符有 26 种选法，其余字符只需避开链上的前一个字符，各有 25 种选法。一共有 `k` 条非空链，所以答案是 `26^k * 25^(n-k) mod (10^9+7)`。

用快速幂求两个幂，时间复杂度为 `O(log n)`，额外空间为 `O(1)`。
