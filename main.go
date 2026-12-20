package main

import (
	"regexp"
	"strings"

	"golang.org/x/text/unicode/norm"
)

// \/:*?"<>| は Windows のファイル名に使えず、全角のまま残す必要があるため対象に含めない
var fullWidth = regexp.MustCompile(`[＃＄％＆＇（）＋，－．０-９；＝＠Ａ-Ｚ［］＾＿｀ａ-ｚ｛｝]`)

const fullWidthOffset = '０' - '0'

// 文字列全体を NFC にすると濁点以外の文字まで変わるため、ひらがな/カタカナと結合文字の組み合わせだけを合成する
var combiningMark = regexp.MustCompile(`[うか-とは-ほゝウカ-トハ-ホワ-ヲヽ]\x{3099}|[は-ほハ-ホ]\x{309A}`)

var symbols = strings.NewReplacer(
	"·", "・",
	"‐", "-",
	"‑", "-",
	"’", "'",
	"♯", "#",
	"　", " ",
	"〜", "～",
)

func normalizeFilename(name string) string {
	normalized := fullWidth.ReplaceAllStringFunc(name, func(s string) string {
		return string([]rune(s)[0] - fullWidthOffset)
	})
	normalized = combiningMark.ReplaceAllStringFunc(normalized, norm.NFC.String)
	return symbols.Replace(normalized)
}

func main() {}
