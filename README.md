# Gemini Embedding 2 マルチモーダル検索

Gemini Embedding 2を使用してテキスト、画像、動画をベクトル化し、検索可能にするツールです。

## セットアップ

### 1. APIキーの取得

[Google AI Studio](https://aistudio.google.com/apikey) から無料のAPIキーを取得

### 2. 環境変数の設定

```bash
export GEMINI_API_KEY="your_api_key_here"
```

### 3. ビルド

```bash
go build
```

## 使い方

### コンテンツのインデックス作成

```bash
# テキストをインデックス
go run main.go index text "猫が走っている動画"

# 画像をインデックス
go run main.go index image ./cat.jpg

# 動画をインデックス（最大120秒、20MB以下）
go run main.go index video ./cat_video.mp4
```

### 検索実行

```bash
# すべてのメディアタイプから検索（デフォルト上位5件）
go run main.go search "猫"

# 特定のメディアタイプに絞って検索
go run main.go search "猫" --type=image,video

# 上位10件を取得
go run main.go search "会議" --top=10
```

### インデックス統計の確認

```bash
go run main.go stats
```

## 技術仕様

- **ベクトル次元数**: 3072
- **対応フォーマット**: 
  - テキスト: 最大8,192トークン
  - 画像: JPEG/PNG形式
  - 動画: MP4/MOV形式、最大120秒
- **保存形式**: JSON（vectors.json）