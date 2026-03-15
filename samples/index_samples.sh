#!/bin/bash

# サンプル画像をインデックスに追加するスクリプト
cd /home/asaifu/gemini_embedding2

echo "サンプル画像をインデックスに追加します..."

# 猫の画像
echo "猫の画像をインデックス中..."
./gemini-embedding-sample index image samples/cat1.jpg
sleep 1
./gemini-embedding-sample index image samples/cat2.jpg
sleep 1
./gemini-embedding-sample index image samples/cat3.jpg
sleep 1

# 犬の画像
echo "犬の画像をインデックス中..."
./gemini-embedding-sample index image samples/dog1.jpg
sleep 1
./gemini-embedding-sample index image samples/dog2.jpg
sleep 1
./gemini-embedding-sample index image samples/dog3.jpg
sleep 1

# 車の画像
echo "車の画像をインデックス中..."
./gemini-embedding-sample index image samples/car1.jpg
sleep 1
./gemini-embedding-sample index image samples/car2.jpg
sleep 1

# 人間の画像
echo "人間の画像をインデックス中..."
./gemini-embedding-sample index image samples/human1.jpg
sleep 1
./gemini-embedding-sample index image samples/human2.jpg
sleep 1

# その他の動物
echo "その他の動物の画像をインデックス中..."
./gemini-embedding-sample index image samples/elephant1.jpg
sleep 1
./gemini-embedding-sample index image samples/bird1.jpg
sleep 1

echo "完了！統計を表示します："
./gemini-embedding-sample stats