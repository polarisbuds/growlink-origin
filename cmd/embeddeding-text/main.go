package main

import (
	"fmt"
	"strings"
)

func main() {
	const orgText = `{#auto}Hello{/auto}
こんにちは
{#auto}

わーるど！
{/auto}, 世界`
	const want = `こんにちは
, 世界`

	cutted := cutByAutoNotifyOnly(orgText)
	fmt.Println("結果", cutted)
	fmt.Println("want", want)
	fmt.Println("result:", cutted == want)
}

const (
	AUTO_NOTIFY_START = "{#auto}"
	AUTO_NOTIFY_END   = "{/auto}"
)

func cutByAutoNotifyOnly(msg string) string {
	var builder strings.Builder
	builder.Grow(len(msg))
	pos := 0
	for {
		idx := strings.Index(msg[pos:], AUTO_NOTIFY_START)
		if idx == -1 {
			builder.WriteString(msg[pos:])
			break
		}
		builder.WriteString(msg[pos : pos+idx])
		searchFrom := pos + idx + len(AUTO_NOTIFY_START)
		endIdx := strings.Index(msg[searchFrom:], AUTO_NOTIFY_END)
		if endIdx == -1 {
			builder.WriteString(msg[pos+idx:])
			break
		}

		pos = searchFrom + endIdx + len(AUTO_NOTIFY_END)
		if strings.HasPrefix(msg[pos:], "\r\n") {
			pos += 2
		} else if strings.HasPrefix(msg[pos:], "\n") {
			pos += 1
		}
	}

	return builder.String()
}
