# normalize-filename

ファイル名を正規化する。

以前作成した
[ファイル名の全角英数を半角に変換.wsf](https://github.com/saasan/WSH/blob/master/%E3%83%95%E3%82%A1%E3%82%A4%E3%83%AB%E5%90%8D%E3%81%AE%E5%85%A8%E8%A7%92%E8%8B%B1%E6%95%B0%E3%82%92%E5%8D%8A%E8%A7%92%E3%81%AB%E5%A4%89%E6%8F%9B.wsf)
の
[Go](https://go.dev/)
版。

## 変換対象

|変換対象|変換後|
|-|-|
|全角英数記号|半角英数記号|
|　 (全角スペース, U+3000)|  (スペース, U+0020)|
|’ (右シングル引用符, U+2019)|' (アポストロフィ, U+0027)|
|♯ (シャープ, U+266F)|# (番号記号, U+0023)|
|〜 (波ダッシュ, U+301C)|～ (全角チルダ, U+FF5E)|
|· (半角中点, U+00B7)|・ (全角中点, U+30FB)|
|‐ (Hyphen, U+2010)|- (Hyphen-Minus, U+002D)|
|‑ (Non-Breaking Hyphen, U+2011)|- (Hyphen-Minus, U+002D)|
|ひらがな/カタカナと結合文字  ゙ (濁点, U+3099) または  ゚ (半濁点, U+309A) の組み合わせ|合成済み文字|
|連続するスペース|スペース1つ|

## インストール

[Releases](https://github.com/saasan/normalize-filename/releases)
から最新の実行ファイルをダウンロードするか、次のコマンドを実行する。

```sh
go install github.com/saasan/normalize-filename@latest
```

## 実行

```sh
normalize-filename 対象ファイル/フォルダ
```

`-` で始まるファイルはオプションとして扱われるため、`./-x.txt` のように指定すること。

## テスト

```sh
go test ./...
```

## コンパイル (Windows 用)

```sh
GOOS=windows GOARCH=amd64 go build -o bin/normalize-filename.exe
```

Visual Studio Code ではデフォルトのビルドタスク
(`Ctrl + Shift + B`) でもコンパイルできる。
この場合 bin ディレクトリに出力される。
