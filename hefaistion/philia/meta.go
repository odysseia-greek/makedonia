package philia

import (
	"context"
	"fmt"

	v1 "github.com/odysseia-greek/makedonia/hefaistion/gen/go/v1"
	"google.golang.org/protobuf/types/known/emptypb"
)

const (
	defaultRandomAmount int32 = 20
	maxRandomAmount     int32 = 100
)

// DictionaryMeta reports migration progress for dictionary entries. An entry is
// considered updated when it has at least one structured definition grade.
func (e *ExactServiceImpl) DictionaryMeta(ctx context.Context, _ *emptypb.Empty) (*v1.DictionaryMetaResponse, error) {
	updatedQuery := map[string]interface{}{
		"query": map[string]interface{}{
			"exists": map[string]interface{}{"field": "definitions.grade"},
		},
		"size":             0,
		"track_total_hits": true,
	}

	totalQuery := map[string]interface{}{
		"query":            map[string]interface{}{"match_all": map[string]interface{}{}},
		"size":             0,
		"track_total_hits": true,
	}
	total, err := e.Elastic.Query().MatchWithContext(ctx, e.Index, totalQuery)
	if err != nil {
		return nil, fmt.Errorf("count dictionary records: %w", err)
	}
	updated, err := e.Elastic.Query().MatchWithContext(ctx, e.Index, updatedQuery)
	if err != nil {
		return nil, fmt.Errorf("count updated dictionary records: %w", err)
	}

	totalCount := total.Hits.Total.Value
	updatedCount := updated.Hits.Total.Value
	legacyCount := totalCount - updatedCount
	if legacyCount < 0 {
		legacyCount = 0
	}

	return &v1.DictionaryMetaResponse{
		TotalRecords:   int32(totalCount),
		UpdatedRecords: int32(updatedCount),
		LegacyRecords:  int32(legacyCount),
	}, nil
}

// RandomExtendedWords returns a random sample of entries that have structured
// definitions. Only the Greek headword is fetched from Elasticsearch.
func (e *ExactServiceImpl) RandomExtendedWords(ctx context.Context, request *v1.RandomExtendedWordsRequest) (*v1.RandomExtendedWordsResponse, error) {
	amount := normalizeRandomAmount(request)
	query := map[string]interface{}{
		"query": map[string]interface{}{
			"function_score": map[string]interface{}{
				"query": map[string]interface{}{
					"exists": map[string]interface{}{"field": "definitions.grade"},
				},
				"random_score": map[string]interface{}{},
			},
		},
		"_source": []string{"greek"},
		"size":    amount,
	}

	searchResult, err := e.Elastic.Query().MatchWithContext(ctx, e.Index, query)
	if err != nil {
		return nil, fmt.Errorf("get random extended dictionary records: %w", err)
	}

	words := make([]string, 0, len(searchResult.Hits.Hits))
	for _, hit := range searchResult.Hits.Hits {
		if greek, ok := hit.Source["greek"].(string); ok {
			words = append(words, greek)
		}
	}

	return &v1.RandomExtendedWordsResponse{Greek: words}, nil
}

func normalizeRandomAmount(request *v1.RandomExtendedWordsRequest) int32 {
	if request == nil || request.Amount <= 0 {
		return defaultRandomAmount
	}
	if request.Amount > maxRandomAmount {
		return maxRandomAmount
	}
	return request.Amount
}
