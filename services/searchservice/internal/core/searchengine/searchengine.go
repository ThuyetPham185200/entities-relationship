package searchengine

import (
	"fmt"
	"strings"

	"github.com/blevesearch/bleve/v2"
)

type SearchEngine struct {
	index bleve.Index
}

func NewSearchEngine(indexPath string) (*SearchEngine, error) {
	var index bleve.Index
	var err error

	index, err = bleve.Open(indexPath)
	if err == bleve.ErrorIndexPathDoesNotExist {
		mapping := bleve.NewIndexMapping()
		index, err = bleve.New(indexPath, mapping)
	}
	if err != nil {
		return nil, err
	}

	return &SearchEngine{index: index}, nil
}

func (s *SearchEngine) IndexEntity(id, name string) error {
	doc := map[string]string{
		"name": name,
	}
	return s.index.Index(id, doc)
}

func (s *SearchEngine) DeleteEntity(id string) error {
	return s.index.Delete(id)
}

func (s *SearchEngine) Search(keyword string, size int) ([]map[string]interface{}, error) {
	keyword = strings.TrimSpace(keyword)
	if keyword == "" {
		return nil, nil
	}
	query := bleve.NewQueryStringQuery(fmt.Sprintf("name:%s*", keyword)) // prefix search
	searchRequest := bleve.NewSearchRequestOptions(query, size, 0, false)
	searchResult, err := s.index.Search(searchRequest)

	fmt.Println(searchResult.Hits, size)

	if err != nil {
		return nil, err
	}

	results := []map[string]interface{}{}
	for _, hit := range searchResult.Hits {
		results = append(results, map[string]interface{}{
			"id":    hit.ID,
			"score": hit.Score,
		})
	}
	return results, nil
}
