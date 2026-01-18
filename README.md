# Sample DNS Server

学習・検証用のシンプルなDNSサーバー実装です。`github.com/miekg/dns`ライブラリを使用して、フルリゾルバー機能を持つDNSサーバーを実装しています。

## 機能

- **A/AAAAレコード対応**: IPv4/IPv6アドレスの解決
- **フルリゾルバー**: ルートサーバーから階層的に問い合わせを行う再帰的DNS解決
- **TTL管理付きキャッシュ**: 問い合わせ結果をキャッシュしてパフォーマンス向上
- **手動レコード登録**: ローカルにDNSレコードを登録可能
- **UDP/TCP対応**: 標準的なDNSプロトコルに対応

## Getting Started

このプロジェクトをローカルマシンで動作させる手順です。

## ビルドと実行

### ビルド
```bash
make build
# または
go build -o dns-server cmd/api/main.go
```

### 実行（sudoが必要）
DNSサーバーはデフォルトでポート53を使用するため、root権限が必要です。

```bash
sudo ./dns-server
# または別のポートを指定
DNS_PORT=5353 ./dns-server
```

### テスト実行
```bash
make test
# または
go test ./internal/dns/... -v
```

## 使い方

### 1. ローカルレコードの登録

プログラム内で手動でレコードを登録できます。[internal/dns/server.go](internal/dns/server.go)を編集：

```go
dnsServer := NewDNSServer(dnsPort)

// レコードを追加
dnsServer.GetRecordStore().Add(DNSRecord{
    Domain: "test.local.",
    Type:   dns.TypeA,
    Value:  "192.168.1.100",
    TTL:    300,
})
```

### 2. DNS問い合わせテスト

#### 登録したレコードへの問い合わせ
```bash
# sudoで起動
sudo ./dns-server

# 別のターミナルで
dig @localhost test.local A
```

#### 外部ドメインへの再帰的問い合わせ
```bash
dig @localhost google.com A
dig @localhost example.com AAAA
```

### 3. キャッシュの動作確認

同じドメインを2回問い合わせると、2回目はキャッシュから返されるため高速です：

```bash
# 1回目（ルートサーバーから再帰的に解決）
time dig @localhost example.com A

# 2回目（キャッシュから返却）
time dig @localhost example.com A
```

## プロジェクト構造

```
sample-dns/
├── cmd/
│   └── api/
│       └── main.go              # エントリーポイント
├── internal/
│   └── dns/                     # DNS機能の実装
│       ├── cache.go             # TTL管理付きキャッシュ
│       ├── cache_test.go
│       ├── records.go           # レコードストレージ
│       ├── records_test.go
│       ├── resolver.go          # 再帰的DNS解決
│       ├── handler.go           # DNS問い合わせハンドラー
│       ├── server.go            # DNSサーバーライフサイクル
│       └── root_servers.go      # ルートサーバー定義
├── go.mod
├── go.sum
└── README.md
```

## アーキテクチャ

### 解決フロー

1. **ローカルレコードチェック**: 手動登録したレコードを確認
2. **キャッシュチェック**: キャッシュに有効なエントリがあるか確認
3. **再帰的解決**:
   - ルートサーバーに問い合わせ
   - NSレコードをたどってTLDサーバーへ
   - NSレコードをたどって権威サーバーへ
   - 最終的なA/AAAAレコードを取得
4. **キャッシュ保存**: 取得した結果をTTLと共にキャッシュ
5. **結果返却**: クライアントに結果を返す

### キャッシュ管理

- キーフォーマット: `"domain:qtype"` (例: `"example.com.:1"`)
- バックグラウンドで1分ごとに期限切れエントリを削除
- デフォルトTTL: 300秒

## 設定

環境変数で設定を変更できます：

```bash
# DNSサーバーのポート（デフォルト: 53）
DNS_PORT=5353 ./dns-server

# ログレベル（デフォルト: quiet）
# quiet: クエリと結果のみ表示（簡潔）
# verbose: すべての詳細ログを表示（デバッグ用）
LOG_LEVEL=quiet ./dns-server
LOG_LEVEL=verbose ./dns-server
```

## 制限事項

- 学習・検証用のため、プロダクション利用は想定していません
- A/AAAAレコードのみ対応（CNAME, MX, TXT等は未対応）
- DNSSEC未対応
- レート制限なし
- セキュリティ機能は最小限

## MakeFileコマンド

```bash
# ビルド
make build

# 実行
make run

# テスト
make test

# クリーンアップ
make clean
```
