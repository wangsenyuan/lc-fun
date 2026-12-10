package p4131

import (
	"strconv"
	"strings"
)

func decryptMessage(s string) string {
	var buf strings.Builder
	ss := strings.Split(s, " ")
	for _, s := range ss {
		s = decrypt(s)
		if buf.Len() > 0 {
			buf.WriteByte(' ')
		}
		buf.WriteString(s)
	}
	return buf.String()
}

func decrypt(s string) string {
	i := strings.Index(s, "#")
	w, _ := strconv.Atoi(s[i+1:])
	w %= 26
	w = (26 - w)
	var buf []byte
	for i := range i {
		x := int(s[i] - 'a')
		x += w
		x %= 26
		buf = append(buf, byte(x+'a'))
	}
	return string(buf)
}
