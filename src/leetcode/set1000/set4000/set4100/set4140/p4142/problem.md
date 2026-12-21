# 4142. 最小平衡分割点

[Problem link](https://leetcode.cn/problems/smallest-balanced-split-queries/description/)

给你一个长度为 `n` 且仅由小写英文字母组成的字符串 `s`，以及一个字符串数组 `queries`，其中 `queries[j]` 是一个由两个字符组成的字符串，满足 `queries[j][0] <= queries[j][1]`。

对于一次查询 `queries[j]`，只统计落在区间 `queries[j][0]` 到 `queries[j][1]` 之内（包含边界）的字母。`s` 中的其他所有字母都将被忽略。

如果一个下标 `i`（`0 <= i < n - 1`）满足 `s[0..i]` 中不同字母的数量等于 `s[i + 1..n - 1]` 中不同字母的数量，那么称它为该查询的平衡分割点。

返回一个整数数组 `ans`，其中 `ans[j]` 是对应于 `queries[j]` 的最小平衡分割点下标，如果不存在，则为 -1。

子串是字符串中连续且非空的字符序列。

## Function signature

```go
func balancedSplits(s string, queries []string) []int
```

## Examples

### Example 1

```text
Input: s = "abcba", queries = ["ac","aa","bb","yz"]
Output: [-1,0,1,0]
```

被忽略的字母用 `_` 表示。

| 查询 | 下标 i | s[0..i] | 左侧计数 | s[i+1..n-1] | 右侧计数 | 答案 |
| --- | --- | --- | --- | --- | --- | --- |
| "ac" | 0 | "a" | 1 | "bcba" | 3 | -1 |
| | 1 | "ab" | 2 | "cba" | 3 | |
| | 2 | "abc" | 3 | "ba" | 2 | |
| | 3 | "abcb" | 3 | "a" | 1 | |
| "aa" | 0 | "a" | 1 | "___a" | 1 | 0 |
| "bb" | 1 | "_b" | 1 | "_b_" | 1 | 1 |
| "yz" | 0 | "_" | 0 | "____" | 0 | 0 |

因此，`ans = [-1, 0, 1, 0]`。

### Example 2

```text
Input: s = "aabbc", queries = ["ac","ab","cc","dz"]
Output: [2,1,-1,0]
```

| 查询 | 下标 i | s[0..i] | 左侧计数 | s[i+1..n-1] | 右侧计数 | 答案 |
| --- | --- | --- | --- | --- | --- | --- |
| "ac" | 2 | "aab" | 2 | "bc" | 2 | 2 |
| "ab" | 1 | "aa" | 1 | "bb_" | 1 | 1 |
| "cc" | 0 | "_" | 0 | "___c" | 1 | -1 |
| | 1 | "__" | 0 | "__c" | 1 | |
| | 2 | "___" | 0 | "_c" | 1 | |
| | 3 | "____" | 0 | "c" | 1 | |
| "dz" | 0 | "_" | 0 | "____" | 0 | 0 |

因此，`ans = [2, 1, -1, 0]`。

### Example 3

```text
Input: s = "ab", queries = ["ab","aa","yz"]
Output: [0,-1,0]
```

| 查询 | 下标 i | s[0..i] | 左侧计数 | s[i+1..n-1] | 右侧计数 | 答案 |
| --- | --- | --- | --- | --- | --- | --- |
| "ab" | 0 | "a" | 1 | "b" | 1 | 0 |
| "aa" | 0 | "a" | 1 | "_" | 0 | -1 |
| "yz" | 0 | "_" | 0 | "_" | 0 | 0 |

因此，`ans = [0, -1, 0]`。

## Constraints

- `2 <= n == s.length <= 10^5`
- `s` 仅由小写英文字母组成
- `1 <= queries.length <= 10^5`
- `queries[j].length == 2`
- `queries[j]` 仅包含小写英文字母
- `queries[j][0] <= queries[j][1]`

## Solution

todo
