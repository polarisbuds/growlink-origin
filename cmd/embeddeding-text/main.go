package main

import (
	"fmt"
	"strings"
)

func main() {
	const orgText = `2026年開始のお知らせ
{#mentor}
[mentee]さんが面談を計画しました。2026年の方針説明会は1月15日に実施予定です。
{/mentor}

全体連絡です。2026年もよろしくお願いいたします。
{#mentee}[mentor]さんが面談を計画しました。2026年の目標設定シートを提出してください。{/mentee}
{#mentor}メンター向け追加連絡です。担当メンティーとの初回面談を2月中に実施してください。{/mentor}
共通メッセージです。
{#mentee}メンティー向け追加連絡です。面談前に自己紹介シートを作成してください。{/mentee}`

	cutted, _ := cut(orgText, creatorIsMentee)
	fmt.Println("結果", cutted)
	cutted, _ = cut(orgText, creatorIsMentor)
	fmt.Println("結果", cutted)
}

type CreatorKind int

const (
	creatorIsSystem CreatorKind = iota
	creatorIsMentor
	creatorIsMentee
)

const (
	MENTOR_BLOCK_START = "{#mentor}"
	MENTOR_BLOCK_END   = "{/mentor}"

	MENTEE_BLOCK_START = "{#mentee}"
	MENTEE_BLOCK_END   = "{/mentee}"
)

func cut(msg string, kind CreatorKind) (string, error) {
	if msg == "" {
		return "", nil
	}

	var targetBlockStart, targetBlockEnd string
	var replaceBlockStartPlaceholder, replaceBlockEndPlaceholder string
	switch kind {
	case creatorIsMentee:
		targetBlockStart, targetBlockEnd = MENTEE_BLOCK_START, MENTEE_BLOCK_END
		replaceBlockStartPlaceholder, replaceBlockEndPlaceholder = MENTOR_BLOCK_START, MENTOR_BLOCK_END
	case creatorIsMentor:
		targetBlockStart, targetBlockEnd = MENTOR_BLOCK_START, MENTOR_BLOCK_END
		replaceBlockStartPlaceholder, replaceBlockEndPlaceholder = MENTEE_BLOCK_START, MENTEE_BLOCK_END
	default:
		return "", fmt.Errorf("unexpected CreatorKind: %#v", kind)
	}
	if !strings.Contains(msg, targetBlockStart) || !strings.Contains(msg, targetBlockEnd) {
		return "", fmt.Errorf("placeholder not found or invalid")
	}

	var builder strings.Builder
	builder.Grow(len(msg))
	pos := 0
	for {
		idx := strings.Index(msg[pos:], targetBlockStart)
		if idx == -1 {
			builder.WriteString(msg[pos:])
			break
		}
		start := pos + idx
		builder.WriteString(msg[pos:start])
		searchFrom := start + len(targetBlockStart)
		endIdx := strings.Index(msg[searchFrom:], targetBlockEnd)
		if endIdx == -1 {
			builder.WriteString(msg[start:])
			break
		}

		// 終了タグまで削除。後ろが改行なら行末として飲み込み、文字があれば共通部分として残す
		pos = searchFrom + endIdx + len(targetBlockEnd)
		if strings.HasPrefix(msg[pos:], "\r\n") {
			pos += 2
		} else if strings.HasPrefix(msg[pos:], "\n") {
			pos += 1
		}
	}

	result := stripBlockTags(builder.String(), replaceBlockStartPlaceholder, replaceBlockEndPlaceholder)
	return result, nil
}

// 残す側ブロックのタグを除去する。タグ単独行の改行もまとめて落とす。
func stripBlockTags(msg, startTag, endTag string) string {
	msg = strings.ReplaceAll(msg, startTag+"\r\n", "")
	msg = strings.ReplaceAll(msg, startTag+"\n", "")
	msg = strings.ReplaceAll(msg, startTag, "")
	msg = strings.ReplaceAll(msg, "\r\n"+endTag, "")
	msg = strings.ReplaceAll(msg, "\n"+endTag, "")
	msg = strings.ReplaceAll(msg, endTag, "")
	return msg
}
