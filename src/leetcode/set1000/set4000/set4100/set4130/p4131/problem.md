# 4131. 解密消息

[Problem link](https://leetcode.cn/problems/decrypt-the-message/description/)

给你一个字符串 `s`，表示一条由一个或多个标记（token）组成的加密消息。

每个标记均由小写英文字母组成，后面紧跟一个 `'#'` 和一个表示其加密密钥的整数。标记之间用单个空格分隔。

要解密一个标记，将每个字母向前移动其密钥所指定的位数。字母表是循环的，因此将 `'a'` 向前移动一位会得到 `'z'`。

返回解密后的消息，其中密钥已被移除，解密后的单词保持原有顺序，并用单个空格分隔。

## Function signature

```go
func decryptMessage(s string) string
```

## Examples

### Example 1

```text
Input: s = "abc#1"
Output: "zab"
```

- 标记 `"abc#1"` 的密钥为 1，因此每个字母都向前移动一位。
- 字母 `'a'` 循环到 `'z'`，而 `'b'` 和 `'c'` 分别变成 `'a'` 和 `'b'`。
- 因此，解密后的消息是 `"zab"`。

### Example 2

```text
Input: s = "az#2 bcd#27"
Output: "yx abc"
```

- 标记 `"az#2"` 的密钥为 2，因此其字母向前移动两位，变成 `"yx"`。
- 标记 `"bcd#27"` 的密钥为 27，这等同于向前移动一位。其字母变成 `"abc"`。
- 因此，解密后的消息是 `"yx abc"`。

## Constraints

- `1 <= s.length <= 10^5`
- `s` 由小写英文字母、`'#'`、数字和空格组成。
- 标记之间恰好由一个空格分隔，且不含前导或尾随空格。
- 每个标记包含一个或多个小写英文字母，后面紧跟 `'#'` 以及一个在 `[1, 10^9]` 范围内的整数（不含前导零）。

## Solution

todo
