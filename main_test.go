package main

import "testing"

func TestNormalizeFilenameConvertsFullWidthAndSymbols(t *testing.T) {
	in := "０𩸽１𠮷２🌐３🌕４栁５髙６７８９ＡＢＣＤＥＦＧＨＩＪＫＬＭＮＯＰＱＲＳＴＵＶＷＸＹＺａｂｃｄｅｆｇｈｉｊｋｌｍｎｏｐｑｒｓｔｕｖｗｘｙｚ　＃＄％＆’（）＋，－．；＝＠［］＾＿｀｛｝♯〜·‐‑"
	want := "0𩸽1𠮷2🌐3🌕4栁5髙6789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz #$%&'()+,-.;=@[]^_`{}#～・--"
	if got := normalizeFilename(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNormalizeFilenameComposesCombiningMarks(t *testing.T) {
	in := "ゔがぎぐげござじずぜぞだぢづでどばびぶべぼぱぴぷぺぽヴガギグゲゴザジズゼゾダヂヅデドバビブベボヷヸヹヺパピプペポ"
	want := "ゔがぎぐげござじずぜぞだぢづでどばびぶべぼぱぴぷぺぽヴガギグゲゴザジズゼゾダヂヅデドバビブベボヷヸヹヺパピプペポ"
	if got := normalizeFilename(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
