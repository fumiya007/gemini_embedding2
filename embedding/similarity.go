package embedding

import (
	"math"
	"sort"
)

func CosineSimilarity(a, b []float64) float64 {
	if len(a) != len(b) || len(a) == 0 {
		return 0
	}
	
	var dotProduct, normA, normB float64
	
	for i := range a {
		dotProduct += a[i] * b[i]
		normA += a[i] * a[i]
		normB += b[i] * b[i]
	}
	
	if normA == 0 || normB == 0 {
		return 0
	}
	
	return dotProduct / (math.Sqrt(normA) * math.Sqrt(normB))
}

type SimilarityResult struct {
	Index      int
	Similarity float64
}

func RankBySimilarity(query []float64, candidates [][]float64) []int {
	results := make([]SimilarityResult, 0, len(candidates))
	
	for i, candidate := range candidates {
		similarity := CosineSimilarity(query, candidate)
		results = append(results, SimilarityResult{
			Index:      i,
			Similarity: similarity,
		})
	}
	
	sort.Slice(results, func(i, j int) bool {
		return results[i].Similarity > results[j].Similarity
	})
	
	indices := make([]int, len(results))
	for i, result := range results {
		indices[i] = result.Index
	}
	
	return indices
}