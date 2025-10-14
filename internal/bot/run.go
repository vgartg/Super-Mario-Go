package bot

import (
	"fmt"
	"strings"

	"mario/internal/engine"
)

// WideView is the visible width of a 16:9 screen in game pixels.
const WideView = 427

// String packs a run into "buttonsxframes" words.
func (r Run) String() string {
	var words []string
	for i := 0; i < len(r); {
		n := i
		for n < len(r) && r[n] == r[i] {
			n++
		}
		words = append(words, fmt.Sprintf("%dx%d", r[i], n-i))
		i = n
	}
	return strings.Join(words, " ")
}

// Parse is the reverse of String.
func Parse(s string) (Run, error) {
	var r Run
	for _, word := range strings.Fields(s) {
		var b engine.Buttons
		var n int
		if _, err := fmt.Sscanf(word, "%dx%d", &b, &n); err != nil {
			return nil, fmt.Errorf("bad word %q: %w", word, err)
		}
		for range n {
			r = append(r, b)
		}
	}
	return r, nil
}
