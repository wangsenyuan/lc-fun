# 4148. 字符总分

[Problem link](https://leetcode.cn/problems/total-character-score/description/)

给你两个字符串 `word` 和 `chars`，以及一个与 `chars` 长度相同的整数数组 `limits`。

对于每个下标 `i`，`chars[i]` 在 `word` 中的前 `limits[i]` 次出现各得 1 分。

此后，`chars[i]` 每次出现得 0 分。`word` 中未出现在 `chars` 中的字符也各得 0 分。

返回 `word` 的总分，即其中所有字符的得分之和。

## Function signature

```go
func calculateScore(word string, chars string, limits []int) int
```

## Examples

### Example 1

```text
Input: word = "aabbc", chars = "abc", limits = [2,1,3]
Output: 4
```

- `'a'` 出现了两次，每次得 1 分。
- `'b'` 第一次出现得 1 分，第二次出现得 0 分。
- `'c'` 只出现了一次，得 1 分。

因此，总分为 `2 + 1 + 1 = 4`。

### Example 2

```text
Input: word = "aba", chars = "abc", limits = [1,2,5]
Output: 2
```

- `'a'` 第一次出现得 1 分，第二次出现得 0 分。
- `'b'` 只出现了一次，得 1 分。
- `'c'` 未在 `word` 中出现，因此得 0 分。

因此，总分为 `1 + 1 + 0 = 2`。

### Example 3

```text
Input: word = "leetcode", chars = "etc", limits = [2,1,2]
Output: 4
```

- `'e'` 前两次出现各得 1 分，第三次出现得 0 分。
- `'t'` 只出现了一次，得 1 分。
- `'c'` 只出现了一次，得 1 分。
- 其余字符（`'l'`、`'o'`、`'d'`）均未出现在 `chars` 中，因此各得 0 分。

因此，总分为 `2 + 1 + 1 = 4`。

## Constraints

- `1 <= word.length <= 100`
- `1 <= chars.length == limits.length <= 26`
- `1 <= limits[i] <= 100`
- `word` 和 `chars` 仅由小写英文字母组成。
- `chars` 中的所有字符互不相同。

## Solution

todo
