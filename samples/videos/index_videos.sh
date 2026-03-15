#!/bin/bash

echo "動画をベクトル化してインデックスに追加します..."
echo "対象ディレクトリ: $(pwd)"

# APIキーの確認
if [ -z "$GEMINI_API_KEY" ]; then
    echo "エラー: GEMINI_API_KEY が設定されていません"
    echo "以下のコマンドで設定してください:"
    echo "export GEMINI_API_KEY=\"your_api_key_here\""
    exit 1
fi

# 動画ファイルを取得
videos=($(find . -name "*.mp4" -o -name "*.mov" | sort))
total=${#videos[@]}

if [ $total -eq 0 ]; then
    echo "動画ファイルが見つかりません"
    exit 1
fi

echo "発見された動画: ${total}本"
echo ""

count=0
success=0
failed=0

for video in "${videos[@]}"; do
    count=$((count + 1))
    filename=$(basename "$video")
    
    # ファイルサイズをチェック
    if [ -f "$video" ]; then
        size=$(stat -c%s "$video" 2>/dev/null || stat -f%z "$video" 2>/dev/null)
        size_mb=$((size / 1024 / 1024))
        
        echo "[$count/$total] $filename をベクトル化中... (${size_mb}MB)"
        
        if [ "$size" -gt 20971520 ]; then  # 20MB超過
            echo "  ❌ スキップ: ファイルサイズが20MBを超えています (${size_mb}MB)"
            failed=$((failed + 1))
        elif [ "$size" -eq 0 ]; then  # 空ファイル
            echo "  ❌ スキップ: ファイルが空です"
            failed=$((failed + 1))
        else
            # ベクトル化実行
            if ../../gemini-embedding-sample index video "$video"; then
                echo "  ✅ 完了: $filename"
                success=$((success + 1))
            else
                echo "  ❌ 失敗: $filename"
                failed=$((failed + 1))
            fi
            
            # レート制限対策（60リクエスト/分 = 1秒間隔）
            if [ $count -lt $total ]; then
                echo "  ⏳ 1秒待機中..."
                sleep 1
            fi
        fi
    else
        echo "  ❌ ファイルが存在しません: $filename"
        failed=$((failed + 1))
    fi
    echo ""
done

echo "=========================================="
echo "ベクトル化完了"
echo "成功: $success 本"
echo "失敗: $failed 本" 
echo "合計: $total 本"
echo "=========================================="

if [ $success -gt 0 ]; then
    echo ""
    echo "インデックス統計:"
    ../../gemini-embedding-sample stats
fi