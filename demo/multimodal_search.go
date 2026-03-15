package demo

import (
	"fmt"
	"gemini-embedding-sample/embedding"
	"gemini-embedding-sample/search"
	"gemini-embedding-sample/storage"
	"os"
	"path/filepath"
	"strings"
)

const defaultStorePath = "vectors.json"

func IndexText(apiKey, text string) error {
	store, err := storage.LoadVectorStore(defaultStorePath)
	if err != nil {
		return fmt.Errorf("failed to load vector store: %w", err)
	}
	
	fmt.Printf("📝 テキストをインデックス中: \"%s\"\n", text)
	
	emb, err := embedding.GetTextEmbedding(apiKey, text)
	if err != nil {
		return fmt.Errorf("failed to get text embedding: %w", err)
	}
	
	id := store.AddText(text, emb)
	
	if err := store.Save(defaultStorePath); err != nil {
		return fmt.Errorf("failed to save vector store: %w", err)
	}
	
	fmt.Printf("✅ テキストをインデックスに追加しました (ID: %s)\n", id)
	return nil
}

func IndexImage(apiKey, imagePath string) error {
	if _, err := os.Stat(imagePath); err != nil {
		return fmt.Errorf("image file not found: %w", err)
	}
	
	store, err := storage.LoadVectorStore(defaultStorePath)
	if err != nil {
		return fmt.Errorf("failed to load vector store: %w", err)
	}
	
	absPath, _ := filepath.Abs(imagePath)
	fmt.Printf("🖼️  画像をインデックス中: %s\n", filepath.Base(imagePath))
	
	emb, err := embedding.GetImageEmbedding(apiKey, imagePath)
	if err != nil {
		return fmt.Errorf("failed to get image embedding: %w", err)
	}
	
	id := store.AddImage(absPath, emb)
	
	if err := store.Save(defaultStorePath); err != nil {
		return fmt.Errorf("failed to save vector store: %w", err)
	}
	
	fmt.Printf("✅ 画像をインデックスに追加しました (ID: %s)\n", id)
	return nil
}

func IndexVideo(apiKey, videoPath string) error {
	if _, err := os.Stat(videoPath); err != nil {
		return fmt.Errorf("video file not found: %w", err)
	}
	
	store, err := storage.LoadVectorStore(defaultStorePath)
	if err != nil {
		return fmt.Errorf("failed to load vector store: %w", err)
	}
	
	absPath, _ := filepath.Abs(videoPath)
	fmt.Printf("🎬 動画をインデックス中: %s\n", filepath.Base(videoPath))
	
	emb, err := embedding.GetVideoEmbedding(apiKey, videoPath)
	if err != nil {
		return fmt.Errorf("failed to get video embedding: %w", err)
	}
	
	id := store.AddVideo(absPath, emb)
	
	if err := store.Save(defaultStorePath); err != nil {
		return fmt.Errorf("failed to save vector store: %w", err)
	}
	
	fmt.Printf("✅ 動画をインデックスに追加しました (ID: %s)\n", id)
	return nil
}

func SearchMultimodal(apiKey, query string, mediaTypes []string, topK int) error {
	store, err := storage.LoadVectorStore(defaultStorePath)
	if err != nil {
		return fmt.Errorf("failed to load vector store: %w", err)
	}
	
	if len(store.Items) == 0 {
		fmt.Println("⚠️  インデックスが空です。先にコンテンツをインデックスしてください。")
		return nil
	}
	
	var types []storage.MediaType
	if len(mediaTypes) > 0 {
		for _, t := range mediaTypes {
			switch strings.ToLower(t) {
			case "text":
				types = append(types, storage.MediaTypeText)
			case "image":
				types = append(types, storage.MediaTypeImage)
			case "video":
				types = append(types, storage.MediaTypeVideo)
			}
		}
	}
	
	fmt.Printf("🔍 検索クエリ: \"%s\"\n", query)
	if len(types) > 0 {
		fmt.Printf("   対象: %v\n", mediaTypes)
	} else {
		fmt.Println("   対象: すべて")
	}
	fmt.Println()
	
	fmt.Println("クエリをベクトル化中...")
	queryEmb, err := embedding.GetTextEmbedding(apiKey, query)
	if err != nil {
		return fmt.Errorf("failed to get query embedding: %w", err)
	}
	
	engine := search.NewSearchEngine(store)
	results := engine.Search(queryEmb, types, topK)
	
	if len(results) == 0 {
		fmt.Println("検索結果がありません。")
		return nil
	}
	
	fmt.Printf("\n=== 検索結果 (上位%d件) ===\n\n", len(results))
	
	for i, result := range results {
		barLength := int(result.Similarity * 40)
		bar := strings.Repeat("█", barLength)
		
		fmt.Printf("%d. スコア: %.4f  %s\n", i+1, result.Similarity, bar)
		
		switch result.Item.Type {
		case storage.MediaTypeText:
			fmt.Printf("   📝 [テキスト] %s\n", result.Item.Content)
		case storage.MediaTypeImage:
			fmt.Printf("   🖼️  [画像] %s\n", result.Item.Content)
			if result.Item.FilePath != "" {
				fmt.Printf("      パス: %s\n", result.Item.FilePath)
			}
		case storage.MediaTypeVideo:
			fmt.Printf("   🎬 [動画] %s\n", result.Item.Content)
			if result.Item.FilePath != "" {
				fmt.Printf("      パス: %s\n", result.Item.FilePath)
			}
		}
		
		fmt.Printf("   ID: %s | 登録日時: %s\n\n", result.Item.ID, result.Item.CreatedAt.Format("2006-01-02 15:04:05"))
	}
	
	return nil
}

func ShowStats() error {
	store, err := storage.LoadVectorStore(defaultStorePath)
	if err != nil {
		return fmt.Errorf("failed to load vector store: %w", err)
	}
	
	textCount := 0
	imageCount := 0
	videoCount := 0
	
	for _, item := range store.Items {
		switch item.Type {
		case storage.MediaTypeText:
			textCount++
		case storage.MediaTypeImage:
			imageCount++
		case storage.MediaTypeVideo:
			videoCount++
		}
	}
	
	fmt.Println("=== インデックス統計 ===")
	fmt.Printf("📝 テキスト: %d件\n", textCount)
	fmt.Printf("🖼️  画像: %d件\n", imageCount)
	fmt.Printf("🎬 動画: %d件\n", videoCount)
	fmt.Printf("──────────────\n")
	fmt.Printf("合計: %d件\n", len(store.Items))
	
	return nil
}