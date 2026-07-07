package sel

import "testing"

func FuzzLexerParser(f *testing.F) {
	seeds := []string{
		`1 + 2`,
		`IF score > 700 THEN "APPROVE" ELSE "REVIEW"`,
		`decision("APPROVE", [], {"score": 720})`,
		`fn add(x) { x + 1 }; add(2)`,
	}
	for _, seed := range seeds {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, expression string) {
		if len(expression) > 512 {
			t.Skip()
		}
		lexer := NewLexer(expression)
		parser, err := NewParser(lexer)
		if err != nil {
			return
		}
		_, _ = parser.Parse()
	})
}
