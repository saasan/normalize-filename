package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"runtime/debug"
)

const usage = `normalize-filename - ファイル名を正規化する

使い方:
  normalize-filename <ファイルまたはフォルダ>...
  normalize-filename -h | --help
  normalize-filename --version

フォルダを指定すると、中のファイルとフォルダの名前もすべて変更する。
- で始まるファイルは ./-x.txt のように指定する。
`

// go build はタグ付きのクリーンなコミットなら v1.1.0、それ以外は疑似バージョンを
// Main.Version に埋め込む。-ldflags -X で上書きする必要はない。
func versionString(info *debug.BuildInfo, ok bool) string {
	if !ok || info == nil || info.Main.Version == "" {
		return "normalize-filename (devel)"
	}
	return "normalize-filename " + info.Main.Version
}

// exit が true であれば、ヘルプかバージョンかエラーを表示済みで、code で終了する。
func parseArgs(args []string, stdout, stderr io.Writer) (paths []string, code int, exit bool) {
	fl := flag.NewFlagSet("normalize-filename", flag.ContinueOnError)
	// flag の既定出力は英語なので捨て、使い方は usage の文で出す。
	fl.SetOutput(io.Discard)
	showVersion := fl.Bool("version", false, "")

	usageError := func(msg string) ([]string, int, bool) {
		fmt.Fprintf(stderr, "%s\n\n%s", msg, usage)
		return nil, 2, true
	}

	err := fl.Parse(args)
	switch {
	case errors.Is(err, flag.ErrHelp):
		fmt.Fprint(stdout, usage)
		return nil, 0, true
	case err != nil:
		return usageError("オプションが正しくありません: " + err.Error())
	case *showVersion:
		if fl.NArg() != 0 {
			return usageError("--version の後ろに引数は指定できません")
		}
		fmt.Fprintln(stdout, versionString(debug.ReadBuildInfo()))
		return nil, 0, true
	}
	return fl.Args(), 0, false
}
