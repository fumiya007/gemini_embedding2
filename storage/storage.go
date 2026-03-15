package storage

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"time"
)

type MediaType string

const (
	MediaTypeText  MediaType = "text"
	MediaTypeImage MediaType = "image"
	MediaTypeVideo MediaType = "video"
)

type EmbeddingItem struct {
	ID         string    `json:"id"`
	Type       MediaType `json:"type"`
	Content    string    `json:"content"`
	FilePath   string    `json:"file_path,omitempty"`
	Embedding  []float64 `json:"embedding"`
	CreatedAt  time.Time `json:"created_at"`
}

type VectorStore struct {
	Items []EmbeddingItem `json:"items"`
}

func NewVectorStore() *VectorStore {
	return &VectorStore{
		Items: []EmbeddingItem{},
	}
}

func LoadVectorStore(path string) (*VectorStore, error) {
	file, err := os.Open(path)
	if err != nil {
		if os.IsNotExist(err) {
			return NewVectorStore(), nil
		}
		return nil, err
	}
	defer file.Close()
	
	data, err := io.ReadAll(file)
	if err != nil {
		return nil, err
	}
	
	var store VectorStore
	if err := json.Unmarshal(data, &store); err != nil {
		return nil, err
	}
	
	return &store, nil
}

func (vs *VectorStore) Save(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	
	data, err := json.MarshalIndent(vs, "", "  ")
	if err != nil {
		return err
	}
	
	return os.WriteFile(path, data, 0644)
}

func (vs *VectorStore) AddText(content string, embedding []float64) string {
	id := fmt.Sprintf("text_%d", len(vs.Items)+1)
	item := EmbeddingItem{
		ID:        id,
		Type:      MediaTypeText,
		Content:   content,
		Embedding: embedding,
		CreatedAt: time.Now(),
	}
	vs.Items = append(vs.Items, item)
	return id
}

func (vs *VectorStore) AddImage(filePath string, embedding []float64) string {
	id := fmt.Sprintf("image_%d", len(vs.Items)+1)
	item := EmbeddingItem{
		ID:        id,
		Type:      MediaTypeImage,
		FilePath:  filePath,
		Content:   filepath.Base(filePath),
		Embedding: embedding,
		CreatedAt: time.Now(),
	}
	vs.Items = append(vs.Items, item)
	return id
}

func (vs *VectorStore) AddVideo(filePath string, embedding []float64) string {
	id := fmt.Sprintf("video_%d", len(vs.Items)+1)
	item := EmbeddingItem{
		ID:        id,
		Type:      MediaTypeVideo,
		FilePath:  filePath,
		Content:   filepath.Base(filePath),
		Embedding: embedding,
		CreatedAt: time.Now(),
	}
	vs.Items = append(vs.Items, item)
	return id
}

func (vs *VectorStore) GetItemsByType(mediaTypes []MediaType) []EmbeddingItem {
	if len(mediaTypes) == 0 {
		return vs.Items
	}
	
	typeMap := make(map[MediaType]bool)
	for _, t := range mediaTypes {
		typeMap[t] = true
	}
	
	var filtered []EmbeddingItem
	for _, item := range vs.Items {
		if typeMap[item.Type] {
			filtered = append(filtered, item)
		}
	}
	
	return filtered
}