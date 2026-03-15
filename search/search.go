package search

import (
	"gemini-embedding-sample/embedding"
	"gemini-embedding-sample/storage"
	"sort"
)

type SearchResult struct {
	Item       storage.EmbeddingItem
	Similarity float64
}

type SearchEngine struct {
	Store *storage.VectorStore
}

func NewSearchEngine(store *storage.VectorStore) *SearchEngine {
	return &SearchEngine{
		Store: store,
	}
}

func (se *SearchEngine) Search(queryEmbedding []float64, mediaTypes []storage.MediaType, topK int) []SearchResult {
	items := se.Store.GetItemsByType(mediaTypes)
	
	if len(items) == 0 {
		return []SearchResult{}
	}
	
	results := make([]SearchResult, 0, len(items))
	
	for _, item := range items {
		similarity := embedding.CosineSimilarity(queryEmbedding, item.Embedding)
		results = append(results, SearchResult{
			Item:       item,
			Similarity: similarity,
		})
	}
	
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})
	
	if topK > 0 && topK < len(results) {
		results = results[:topK]
	}
	
	return results
}