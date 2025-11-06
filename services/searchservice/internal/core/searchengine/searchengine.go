package searchengine

import (
	"searchservice/internal/core/searchengine/trie"
)

type SearchEngine struct {
	index *trie.Trie
}

func NewSearchEngine() (*SearchEngine, error) {
	index := trie.NewTrie()

	return &SearchEngine{index: index}, nil
}

func (s *SearchEngine) IndexEntity(id, name string) {
	// //fmt.Println(name)

	// // ✅ Ghi name vào file names.txt (append mode)
	// f, err := os.OpenFile("names.txt", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	// if err != nil {
	// 	log.Printf("❌ Cannot open names.txt: %v", err)
	// 	return
	// }
	// defer f.Close()

	// if _, err := f.WriteString(name + "\n"); err != nil {
	// 	log.Printf("❌ Cannot write to names.txt: %v", err)
	// 	return
	// }

	// // ✅ Tiếp tục insert vào Trie
	s.index.InsertWord(id, name)
}

func (s *SearchEngine) DeleteEntity(w string) bool {
	return s.index.DeleteWord(w)
}

// Search returns a list of matches for a given keyword
func (s *SearchEngine) Search(keyword string, size int) ([]trie.WordWithID, error) {
	results := s.index.Search(keyword)

	// Limit to 'size' results if specified
	if size > 0 && len(results) > size {
		results = results[:size]
	}

	return results, nil
}
