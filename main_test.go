package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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

func TestNormalizeFilenameCollapsesConsecutiveSpaces(t *testing.T) {
	in := "a  b　 c　　d   e.txt"
	want := "a b c d e.txt"
	if got := normalizeFilename(in); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func runForTest(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func createFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func assertExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); err != nil {
		t.Errorf("%s が存在しない: %v", path, err)
	}
}

func assertNotExists(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); err == nil {
		t.Errorf("%s が存在する", path)
	}
}

func TestRunNormalizesFolderAndItsContents(t *testing.T) {
	tmp := t.TempDir()
	dirs := []string{"０", "𩸽", "１", "𠮷", "２", "🌐", "３", "🌕", "４"}
	normalizedDirs := []string{"0", "𩸽", "1", "𠮷", "2", "🌐", "3", "🌕", "4"}
	createFile(t, filepath.Join(append(append([]string{tmp}, dirs...), "５６７８９ＡＢＣＤＥＦＧＨＩＪＫＬＭＮＯＰＱＲＳＴＵＶＷＸＹＺａｂｃｄｅｆｇｈｉｊｋｌｍｎｏｐｑｒｓｔｕｖｗｘｙｚ　＃＄％＆’（）＋，－．；＝＠［］＾＿｀｛｝♯〜·‐‑.txt")...), "")

	// 指定したフォルダ自身も変換されることを確かめるため、TempDir のひとつ下を指定する
	runForTest(filepath.Join(tmp, dirs[0]))

	assertExists(t, filepath.Join(append(append([]string{tmp}, normalizedDirs...), "56789ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz #$%&'()+,-.;=@[]^_`{}#～・--.txt")...))
}

func TestRunNormalizesSingleFile(t *testing.T) {
	tmp := t.TempDir()
	createFile(t, filepath.Join(tmp, "ＡＢＣ.txt"), "")

	_, stdout, _ := runForTest(filepath.Join(tmp, "ＡＢＣ.txt"))

	assertExists(t, filepath.Join(tmp, "ABC.txt"))
	if !strings.Contains(stdout, "処理対象ファイル: ") {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestRunSkipsExistingDestination(t *testing.T) {
	tmp := t.TempDir()
	createFile(t, filepath.Join(tmp, "ABC.txt"), "keep")
	createFile(t, filepath.Join(tmp, "ＡＢＣ.txt"), "")
	createFile(t, filepath.Join(tmp, "ＤＥＦ.txt"), "")

	_, _, stderr := runForTest(tmp)

	if b, err := os.ReadFile(filepath.Join(tmp, "ABC.txt")); err != nil || string(b) != "keep" {
		t.Errorf("ABC.txt が上書きされた: %q, %v", b, err)
	}
	assertExists(t, filepath.Join(tmp, "ＡＢＣ.txt"))
	assertExists(t, filepath.Join(tmp, "DEF.txt"))
	if !strings.Contains(stderr, "ファイル名の変更に失敗しました。") {
		t.Errorf("stderr = %q", stderr)
	}
}

func TestRunContinuesAfterMissingPath(t *testing.T) {
	tmp := t.TempDir()
	createFile(t, filepath.Join(tmp, "ＡＢＣ.txt"), "")

	code, stdout, _ := runForTest(filepath.Join(tmp, "missing"), filepath.Join(tmp, "ＡＢＣ.txt"))

	assertExists(t, filepath.Join(tmp, "ABC.txt"))
	if code != 0 || !strings.Contains(stdout, "完了") {
		t.Errorf("code = %d, stdout = %q", code, stdout)
	}
}

func TestRunIgnoresSymlinks(t *testing.T) {
	tmp := t.TempDir()
	createFile(t, filepath.Join(tmp, "target"), "")
	if err := os.Symlink(filepath.Join(tmp, "target"), filepath.Join(tmp, "ＬＩＮＫ")); err != nil {
		t.Skip(err)
	}

	runForTest(tmp)

	assertExists(t, filepath.Join(tmp, "ＬＩＮＫ"))
	assertNotExists(t, filepath.Join(tmp, "LINK"))
}

func TestRunPrintsOnlyRenamedEntries(t *testing.T) {
	tmp := t.TempDir()
	createFile(t, filepath.Join(tmp, "abc.txt"), "")

	_, stdout, _ := runForTest(tmp)

	if strings.Contains(stdout, "->") {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestRunWithoutArgs(t *testing.T) {
	code, stdout, stderr := runForTest()

	if code != 1 {
		t.Errorf("code = %d", code)
	}
	if !strings.Contains(stderr, "処理対象のファイルまたはフォルダを指定してください。") {
		t.Errorf("stderr = %q", stderr)
	}
	if strings.Contains(stdout, "完了") {
		t.Errorf("stdout = %q", stdout)
	}
}

func TestIsFileTreatsIrregularFilesAsFiles(t *testing.T) {
	cases := []struct {
		mode fs.FileMode
		want bool
	}{
		{0, true},
		{fs.ModeIrregular, true},
		{fs.ModeDir, false},
		{fs.ModeDir | fs.ModeIrregular, false},
		{fs.ModeSymlink, false},
		{fs.ModeNamedPipe, false},
		{fs.ModeSocket, false},
		{fs.ModeDevice | fs.ModeCharDevice, false},
	}
	for _, c := range cases {
		if got := isFile(c.mode); got != c.want {
			t.Errorf("isFile(%v) = %v, want %v", c.mode, got, c.want)
		}
	}
}
