# サンプル画像

実写画像のコレクション:

- cat1.jpg, cat2.jpg, cat3.jpg - 猫の写真
- dog1.jpg, dog2.jpg, dog3.jpg - 犬の写真
- car1.jpg, car2.jpg - 車の写真
- human1.jpg, human2.jpg - 人間の写真
- elephant1.jpg - 象の写真
- bird1.jpg - 鳥の写真

## インデックス作成

```bash
./index_samples.sh
```

## 検索テスト例

```bash
# 猫を検索
../gemini-embedding-sample search "猫"

# 動物を検索
../gemini-embedding-sample search "動物"

# 乗り物を検索
../gemini-embedding-sample search "車"
```