package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"

	"github.com/saasan/go-term"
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

var consecutiveSpaces = regexp.MustCompile(` {2,}`)

func normalizeFilename(name string) string {
	normalized := fullWidth.ReplaceAllStringFunc(name, func(s string) string {
		return string([]rune(s)[0] - fullWidthOffset)
	})
	normalized = combiningMark.ReplaceAllStringFunc(normalized, norm.NFC.String)
	normalized = symbols.Replace(normalized)
	return consecutiveSpaces.ReplaceAllString(normalized, " ")
}

// Windows では OneDrive のファイルや圧縮されたファイルが ModeIrregular になるため、
// IsRegular() で判定するとこれらが黙って飛ばされる。ModeIrregular もファイルとして扱う。
func isFile(mode fs.FileMode) bool {
	return mode&(fs.ModeType&^fs.ModeIrregular) == 0
}

func renameEntry(path string, stdout io.Writer) error {
	name := filepath.Base(path)
	newName := normalizeFilename(name)
	if newName == name {
		return nil
	}

	fmt.Fprintf(stdout, "%s\n-> %s\n", path, newName)
	newPath := filepath.Join(filepath.Dir(path), newName)
	// os.Rename は変更先のファイルを黙って上書きするため、変更先が既にあれば変更しない
	if _, err := os.Lstat(newPath); err == nil {
		return fmt.Errorf("ファイル名の変更に失敗しました。: %s は既に存在します", newPath)
	} else if !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("ファイル名の変更に失敗しました。: %w", err)
	}
	if err := os.Rename(path, newPath); err != nil {
		return fmt.Errorf("ファイル名の変更に失敗しました。: %w", err)
	}
	return nil
}

// 親の名前を先に変えると子のパスが変わるため、子を先に渡す。
// filepath.WalkDir は親を先に渡すため使わない。
func reverseWalk(root string, fn func(path string), stderr io.Writer) {
	entries, err := os.ReadDir(root)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return
	}
	for _, entry := range entries {
		path := filepath.Join(root, entry.Name())
		switch {
		case entry.IsDir():
			reverseWalk(path, fn, stderr)
		case isFile(entry.Type()):
			fn(path)
		}
	}
	fn(root)
}

func run(args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(stderr, "処理対象のファイルまたはフォルダを指定してください。")
		return 1
	}

	rename := func(path string) {
		if err := renameEntry(path, stdout); err != nil {
			fmt.Fprintln(stderr, err)
		}
	}

	for _, arg := range args {
		absolutePath, err := filepath.Abs(arg)
		if err != nil {
			fmt.Fprintln(stderr, err)
			continue
		}
		info, err := os.Lstat(absolutePath)
		if err != nil {
			fmt.Fprintln(stderr, err)
			continue
		}

		switch {
		case info.IsDir():
			fmt.Fprintf(stdout, "処理対象フォルダ: %s\n", absolutePath)
			reverseWalk(absolutePath, rename, stderr)
		case isFile(info.Mode()):
			fmt.Fprintf(stdout, "処理対象ファイル: %s\n", absolutePath)
			rename(absolutePath)
		}
	}

	fmt.Fprintln(stdout, "完了")
	return 0
}

func main() {
	paths, code, exit := parseArgs(os.Args[1:], os.Stdout, os.Stderr)
	if exit {
		os.Exit(code)
	}
	if code := run(paths, os.Stdout, os.Stderr); code != 0 {
		os.Exit(code)
	}

	if runtime.GOOS == "windows" {
		fmt.Println("Press any key to continue...")
		term.WaitAnyKey()
	}
}
