package trie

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
	Word string `json:"word"`
	ID   string `json:"id"`
}

func (t *Trie) InsertWord(id string, w string) {
	curr := t.head
	for _, r := range w {
		if _, exists := curr.Children[r]; !exists {
			curr.Children[r] = NewTrieNode()
		}
		curr = curr.Children[r]
	}
	curr.IsEnd = true
	curr.Word = w
	curr.ID = id
}

func (t *Trie) DeleteWord(w string) bool {
	return t.delete(t.head, []rune(w), 0)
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

func (t *Trie) Search(prefix string) []WordWithID {
	curr := t.head
	for _, c := range prefix {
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
