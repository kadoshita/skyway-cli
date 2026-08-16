# skyway-cli

[![Test](https://github.com/kadoshita/skyway-cli/actions/workflows/test.yml/badge.svg)](https://github.com/kadoshita/skyway-cli/actions/workflows/test.yml)

SkyWay CLIは、SkyWayを利用したアプリケーションの開発を効率化するためのCLIツールです。

## 注意事項

> [!IMPORTANT]
> このCLIツールは公式として提供している機能ではありません。
> あくまでも個人的に開発したものであり、SkyWay公式のサポートは提供していません。
> 利用される場合は、公式のツールではないことをご理解の上でご利用ください。
> もし不明点や不具合があった場合は、GitHubリポジトリのissueとして連絡いただければ、できる限り対応いたします。

## 主な機能

- **Room API 一式** (`room create`, `room find`, `room get`, `room upsert`, `room close`, `room member remove`, `room watch`) — SkyWayの Channel API 後継である Room API を操作
- **Recording** (`recording start`, `recording get`, `recording stop`) — 録画セッションを Room / Channel の両スコープで作成・停止・取得
- **Auth Token 発行** (`token`) — v3 (最新, 既定) / v2 (レガシー) の Auth Token および Admin Auth Token を発行、`--set` で任意 JSON パスを差し替え可能
- **Auth Token 検証・デコード** (`token verify`, `token decode`) — 署名検証と Claim デコード
- **Auth Token 配信サーバー** (`token serve`) — GET /token で新しいトークンを返す HTTP サーバー
- **Webhook 受信ヘルパー** (`webhook serve`, `webhook verify`, `webhook send`) — HMAC-SHA256 署名検証 + verification handshake 対応、およびダミー Webhook 送信
- **STT** (`stt start`, `stt stop`, `stt get`) — SkyWay Speech-to-Text セッション制御 (β)
- **対話式モード** (`interactive` または `wizard`) — SkyWay の用語を知らなくても、上記コマンドをフォーム入力形式でウィザード実行
- **Channel API** (deprecated) — 既存の `channel create/get/find/watch` は互換のために残していますが、SkyWay 側で非推奨のため Room API への移行を推奨

## コマンドリファレンス

[![Deploy documents](https://github.com/kadoshita/skyway-cli/actions/workflows/pages.yml/badge.svg)](https://github.com/kadoshita/skyway-cli/actions/workflows/pages.yml)

- [skyway-cliコマンドリファレンス](./docs/skyway-cli.md)

## 動作環境

- Go 1.23以上
  - macOS Sonoma 14.6.1、Go 1.23.2で動作確認をしています

## インストール

1. Go 1.23以上をインストールする
2. skyway-cli をインストールする
```shell
go install github.com/kadoshita/skyway-cli@latest
```
3. `~/go/bin` にパスを通す
```shell
export PATH=$PATH:$HOME/go/bin
```
4. 実行できることを確認する
```shell
skyway-cli --help
```

## 設定ファイル

1. リポジトリ内の `.skyway-cli.sample.yaml` を `~/.skyway-cli.yaml` として配置する
```shell
$ cp .skyway-cli.sample.yaml ~/.skyway-cli.yaml
```
2. SkyWay ConsoleからアプリケーションIDとシークレットキーを取得し、設定ファイル中の `<APP_ID>` と `<SECRET_KEY>` を上書きする
3. 必要に応じて `skyway.webhook.signing_key`、`skyway.stt.url` を Console から取得した値で上書きする

## 設定値の読み込み

- skyway-cliは以下の順で設定値を読み込みます
  1. 設定ファイル
  2. 環境変数
  3. コマンドライン引数
- 例えば、 `channel get` コマンドでappIdを指定する場合は、以下のようになります

```shell
# 設定ファイルのskyway.app_idは `da636fdd-22f1-4721-a43b-8efc0f1707ac`
$ SKYWAY_APP_ID=8d89c0ae-8b95-47f8-b87d-7a0decce6887 skyway-cli channel get --app-id f4d2b0f9-0dba-4abc-bc4b-fb051d66923a
# => appIdとしてf4d2b0f9-0dba-4abc-bc4b-fb051d66923aが使われる
```

## 使い方の例

### 対話式モード

```shell
$ skyway-cli interactive
# あるいは alias:
$ skyway-cli wizard
# サブコマンドを指定しない場合もこのモードが起動します:
$ skyway-cli
```

上下キーで操作を選び、各パラメーターを順番に入力していくとコマンドが実行されます。SkyWay の用語 (JTI / SFU / Publication / Member など) を初見でも理解できる説明が各質問に付いています。

### Room API

```shell
# Room を作成
$ skyway-cli room create --name lesson-001

# 名前で検索、なければ作成
$ skyway-cli room upsert --name lesson-001

# Room を閉じる (Channel API には無かった機能)
$ skyway-cli room close --id <room-id>

# メンバーを強制退室 (Channel API には無かった機能)
$ skyway-cli room member remove --room-id <room-id> --member-id <member-id>
```

### Recording

```shell
# Room スコープで録画開始
$ skyway-cli recording start --room-id <room-id> --publication-id <pub-id> \
    --content-type video --output-service aws

# Channel スコープでも従来通り動作
$ skyway-cli recording start --channel-id <channel-id> --publication-id <pub-id> \
    --content-type video --output-service aws
```

### Auth Token v3 (`--set` で任意の値を上書き)

```shell
# 既定の v3 テンプレート + sjson で個別上書き
$ skyway-cli token \
    --set scope.rooms.0.name=lesson-001 \
    --set scope.rooms.0.sfu.enabled=true

# 自作トークンを検証パイプする
$ skyway-cli token | skyway-cli token verify

# v2 で発行したいときは --version 2 (旧テンプレートが必須)
$ skyway-cli token --version 2 --tmpl "$(cat legacy-tmpl.json)"
```

### Webhook 受信ヘルパー

```shell
# 別ターミナルで受信サーバー起動
$ skyway-cli webhook serve --signing-key <hex-key> --port 8080

# ローカルで擬似ペイロード送信
$ TS=$(date +%s)
$ BODY='{"event":"ROOM_MEMBER_JOINED"}'
$ SIG=$(printf '%s%s' "$TS" "$BODY" | openssl dgst -sha256 -hmac <hex-key> | awk '{print $2}')
$ curl -X POST http://localhost:8080/ \
    -H "X-SkyWay-Request-Timestamp: $TS" \
    -H "X-SkyWay-Signature: $SIG" \
    -d "$BODY"

# 単発署名検証 (stdin から body を渡す)
$ printf '%s' "$BODY" | skyway-cli webhook verify \
    --signing-key <hex-key> --timestamp "$TS" --signature "$SIG"

# 受信サーバーの動作確認用: ダミーの署名付き Webhook を送る
# (SkyWay からの本物のイベントを待たずに receiver をテストできる)
$ skyway-cli webhook send \
    --url http://localhost:8080/ \
    --event ROOM_MEMBER_JOINED \
    --signing-key <hex-key> \
    --app-id <app-uuid>

# 送信せず内容だけ確認する (--dry-run)
$ skyway-cli webhook send --event WEBHOOK_URL_VERIFICATION \
    --signing-key <hex-key> --app-id <app-uuid> --dry-run --pretty

# data フィールドを自分で指定する
$ skyway-cli webhook send --url http://localhost:8080/ \
    --event ROOM_CREATED --signing-key <hex-key> --app-id <app-uuid> \
    --data '{"room":{"id":"my-room-id","name":"my-room"}}'
```

## ドキュメントの自動生成

```shell
SKYWAY_CLI_GEN_DOCS=true go run main.go
```
