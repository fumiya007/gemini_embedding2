# Gemini Embedding 2 サンプル実装指示書

## プロジェクト概要

GoogleのGemini Embedding 2（マルチモーダル埋め込みモデル）をGo言語で試すサンプルアプリケーションを実装する。
テキスト同士のコサイン類似度比較から始め、段階的にマルチモーダル対応へ拡張する。

---

## 技術スタック

- **言語**: Go 1.21以上
- **外部ライブラリ**: 基本的に標準ライブラリのみ（net/http, encoding/json, math）
- **API**: Gemini API（Vertex AIではなく、無料枠あり）
- **モデル**: `gemini-embedding-2-preview`

---

## ディレクトリ構成

```
gemini-embedding-sample/
├── CLAUDE.md              # この指示書
├── go.mod
├── main.go                # エントリポイント・CLI
├── embedding/
│   ├── client.go          # Gemini API クライアント
│   └── similarity.go      # コサイン類似度などの計算
├── demo/
│   ├── text_demo.go       # テキスト比較デモ
│   └── multimodal_demo.go # マルチモーダルデモ（画像・音声）
└── README.md
```

---

## 実装フェーズ

### Phase 1: テキスト埋め込み（必須）

`embedding/client.go` に以下を実装すること。

```
- GetTextEmbedding(apiKey, text string) ([]float64, error)
  → Gemini Embedding 2 APIを呼び出してベクトルを返す

- GetBatchEmbeddings(apiKey string, texts []string) ([][]float64, error)
  → 複数テキストを順番に処理してまとめて返す（レート制限を考慮しsleepを入れる）
```

`embedding/similarity.go` に以下を実装すること。

```
- CosineSimilarity(a, b []float64) float64
  → 0〜1の類似度を返す（1が完全一致）

- RankBySimilarity(query []float64, candidates [][]float64) []int
  → 類似度の高い順にcandidatesのインデックスを返す
```

### Phase 2: テキスト検索デモ（必須）

`demo/text_demo.go` で以下のシナリオを実行すること。

**シナリオA: 類似度比較**
クエリ「猫が走っている」に対して以下を比較し、類似度をバーグラフで表示する。
- 「猫が走っている」（完全一致）
- 「ねこが走る動画」（類似）
- 「犬が走っている」（少し違う）
- 「今日の天気は晴れです」（全然違う）

**シナリオB: ミニRAG（社内検索シミュレーション）**
以下のダミーデータをベクトル化してインメモリに保存し、
自然言語クエリで上位3件を検索して表示する。

```go
documents := []string{
    "2024年Q1の売上は前年比120%を達成しました",
    "新製品のマニュアルはPDFで社内サーバーに保存されています",
    "来週の全社会議は月曜日10時からZoomで行います",
    "採用候補者の面接は金曜日14時に予定されています",
    "サーバーのメンテナンスは毎月第一日曜日の深夜2時です",
    "顧客からのクレーム対応マニュアルが更新されました",
}
```

クエリ例: 「売上の情報を教えて」「会議はいつですか」

### Phase 3: マルチモーダルデモ（できれば）

`demo/multimodal_demo.go` で画像ファイルの埋め込みを実装する。

```
- GetImageEmbedding(apiKey, imagePath string) ([]float64, error)
  → PNG/JPEGファイルをbase64エンコードしてAPIに送る
  → 1リクエストに画像は最大6枚まで

- テキスト「猫の画像」と実際の猫画像のベクトルを比較して類似度を表示
```

---

## APIリクエスト仕様

**エンドポイント**
```
POST https://generativelanguage.googleapis.com/v1beta/models/gemini-embedding-2-preview:embedContent?key={API_KEY}
```

**テキストのリクエストボディ**
```json
{
  "model": "models/gemini-embedding-2-preview",
  "content": {
    "parts": [
      { "text": "埋め込みたいテキスト" }
    ]
  }
}
```

**画像のリクエストボディ**
```json
{
  "model": "models/gemini-embedding-2-preview",
  "content": {
    "parts": [
      {
        "inline_data": {
          "mime_type": "image/jpeg",
          "data": "<base64エンコードされた画像データ>"
        }
      }
    ]
  }
}
```

**レスポンス**
```json
{
  "embedding": {
    "values": [0.012, -0.034, 0.087, ...]
  }
}
```

---

## エラーハンドリング

以下のケースを必ずハンドリングすること。

| エラー | 対応 |
|---|---|
| GEMINI_API_KEY未設定 | 起動時にチェックしてexit(1) |
| 429 Too Many Requests | 1秒待ってリトライ（最大3回） |
| 400 Bad Request | エラー内容をそのまま表示 |
| ネットワークエラー | メッセージを表示して終了 |

---

## 出力フォーマット

類似度表示は以下の形式で統一すること。

```
🔍 クエリ: 「猫が走っている」

結果（類似度の高い順）:
  1. 「猫が走っている」      0.9998  ████████████████████ 
  2. 「ねこが走る動画」      0.8821  █████████████████
  3. 「犬が走っている」      0.7943  ███████████████
  4. 「今日の天気は晴れです」 0.5231  ██████████
```

---

## 実行方法

```bash
# 環境変数にAPIキーをセット
export GEMINI_API_KEY="your_api_key_here"

# テキスト比較デモ
go run main.go text

# ミニRAGデモ
go run main.go rag "会議はいつですか"

# 画像デモ（Phase 3）
go run main.go image ./cat.jpg
```

---

## 注意事項

- 無料枠のレート制限は **60リクエスト/分** のため、バッチ処理時は`time.Sleep(time.Second)`を適宜挿入する
- ベクトルの次元数は **3072** （デフォルト）
- 旧モデル `gemini-embedding-001` とはベクトル空間に互換性がないので混在させない
- APIキーをコードにハードコードしないこと（環境変数必須）
- 無料枠ではリクエスト内容がGoogleの製品改善に利用される可能性がある

---

## 参考リンク

- [Gemini Embedding 2 公式ブログ](https://blog.google/innovation-and-ai/models-and-research/gemini-models/gemini-embedding-2/)
- [Gemini API ドキュメント](https://ai.google.dev/gemini-api/docs/embeddings)
- [APIキー取得](https://aistudio.google.com/apikey)
- [料金ページ](https://ai.google.dev/gemini-api/docs/pricing)

