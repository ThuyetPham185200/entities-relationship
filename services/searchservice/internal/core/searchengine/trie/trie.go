package trie

import (
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

type TrieNode struct {
	Children map[rune]*TrieNode
	IsEnd    bool
	Word     string
	ID       string
}

func NewTrieNode() *TrieNode {
	return &TrieNode{
		Children: make(map[rune]*TrieNode),
		IsEnd:    false,
		Word:     "",
		ID:       "",
	}
}

type Trie struct {
	head *TrieNode
}

func NewTrie() *Trie {
	return &Trie{
		head: NewTrieNode(),
	}
}

// WordWithID represents a search result (word + id)
type WordWithID struct {
	Word string `json:"name"`
	ID   string `json:"id"`
}

// ---------- Normalize helper ----------
// and replaces special characters like đ → d, Đ → d.
func normalizeText(s string) string {
	// Chuẩn hóa Unicode để tách dấu (NFD)
	s = norm.NFD.String(s)

	// Bảng thay thế thủ công cho các ký tự đặc biệt
	replacements := map[rune]rune{
		'đ': 'd', 'Đ': 'd',
		'ă': 'a', 'Ă': 'a',
		'â': 'a', 'Â': 'a',
		'ê': 'e', 'Ê': 'e',
		'ô': 'o', 'Ô': 'o',
		'ơ': 'o', 'Ơ': 'o',
		'ư': 'u', 'Ư': 'u',
		'á': 'a', 'à': 'a', 'ả': 'a', 'ã': 'a', 'ạ': 'a',
		'ấ': 'a', 'ầ': 'a', 'ẩ': 'a', 'ẫ': 'a', 'ậ': 'a',
		'ắ': 'a', 'ằ': 'a', 'ẳ': 'a', 'ẵ': 'a', 'ặ': 'a',
		'é': 'e', 'è': 'e', 'ẻ': 'e', 'ẽ': 'e', 'ẹ': 'e',
		'ế': 'e', 'ề': 'e', 'ể': 'e', 'ễ': 'e', 'ệ': 'e',
		'í': 'i', 'ì': 'i', 'ỉ': 'i', 'ĩ': 'i', 'ị': 'i',
		'ó': 'o', 'ò': 'o', 'ỏ': 'o', 'õ': 'o', 'ọ': 'o',
		'ố': 'o', 'ồ': 'o', 'ổ': 'o', 'ỗ': 'o', 'ộ': 'o',
		'ớ': 'o', 'ờ': 'o', 'ở': 'o', 'ỡ': 'o', 'ợ': 'o',
		'ú': 'u', 'ù': 'u', 'ủ': 'u', 'ũ': 'u', 'ụ': 'u',
		'ứ': 'u', 'ừ': 'u', 'ử': 'u', 'ữ': 'u', 'ự': 'u',
		'ý': 'y', 'ỳ': 'y', 'ỷ': 'y', 'ỹ': 'y', 'ỵ': 'y',
		'Á': 'a', 'À': 'a', 'Ả': 'a', 'Ã': 'a', 'Ạ': 'a',
		'É': 'e', 'È': 'e', 'Ẻ': 'e', 'Ẽ': 'e', 'Ẹ': 'e',
		'Í': 'i', 'Ì': 'i', 'Ỉ': 'i', 'Ĩ': 'i', 'Ị': 'i',
		'Ó': 'o', 'Ò': 'o', 'Ỏ': 'o', 'Õ': 'o', 'Ọ': 'o',
		'Ú': 'u', 'Ù': 'u', 'Ủ': 'u', 'Ũ': 'u', 'Ụ': 'u',
		'Ý': 'y', 'Ỳ': 'y', 'Ỷ': 'y', 'Ỹ': 'y', 'Ỵ': 'y',
	}

	var result []rune
	for _, r := range s {
		// Bỏ các dấu kết hợp (Mn)
		if unicode.In(r, unicode.Mn) {
			continue
		}
		// Nếu có trong bảng thay thế thì dùng giá trị thay thế
		if rep, ok := replacements[r]; ok {
			r = rep
		} else {
			r = unicode.ToLower(r)
		}
		result = append(result, r)
	}

	return strings.TrimSpace(string(result))
}

// ---------- Insert ----------
func (t *Trie) InsertWord(id string, w string) {
	normWord := normalizeText(w)
	curr := t.head
	for _, r := range normWord {
		if _, exists := curr.Children[r]; !exists {
			curr.Children[r] = NewTrieNode()
		}
		curr = curr.Children[r]
	}
	curr.IsEnd = true
	curr.Word = w // Keep original for display
	curr.ID = id
}

// ---------- Delete ----------
func (t *Trie) DeleteWord(w string) bool {
	normWord := normalizeText(w)
	return t.delete(t.head, []rune(normWord), 0)
}

func (t *Trie) delete(node *TrieNode, w []rune, depth int) bool {
	if node == nil {
		return false
	}

	if depth == len(w) {
		if node.IsEnd {
			node.IsEnd = false
			node.Word = ""
			node.ID = ""
			return true
		}
		return false
	}

	r := w[depth]
	child, ok := node.Children[r]
	if !ok {
		return false
	}

	allowDelete := t.delete(child, w, depth+1)
	if allowDelete {
		delete(node.Children, r)
	}

	return len(node.Children) == 0 && !node.IsEnd
}

// ---------- Search ----------
func (t *Trie) Search(prefix string) []WordWithID {
	normPrefix := normalizeText(prefix)
	curr := t.head
	for _, c := range normPrefix {
		next, ok := curr.Children[c]
		if !ok {
			return nil
		}
		curr = next
	}
	return t.getWords([]WordWithID{}, curr)
}

func (t *Trie) getWords(res []WordWithID, node *TrieNode) []WordWithID {
	if node == nil {
		return res
	}

	if node.IsEnd {
		res = append(res, WordWithID{
			Word: node.Word,
			ID:   node.ID,
		})
	}

	for _, child := range node.Children {
		res = t.getWords(res, child)
	}

	return res
}
