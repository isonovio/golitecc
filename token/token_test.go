package token

import (
	"testing"
)

// TestTokenStruct tests the Token struct fields
func TestTokenStruct(t *testing.T) {
	tests := []struct {
		name       string
		line       int
		col        int
		expectLine int
		expectCol  int
	}{
		{
			name:       "basic token",
			line:       1,
			col:        0,
			expectLine: 1,
			expectCol:  0,
		},
		{
			name:       "token at line 10, col 5",
			line:       10,
			col:        5,
			expectLine: 10,
			expectCol:  5,
		},
		{
			name:       "token at large line number",
			line:       1000,
			col:        999,
			expectLine: 1000,
			expectCol:  999,
		},
		{
			name:       "token at zero position",
			line:       0,
			col:        0,
			expectLine: 0,
			expectCol:  0,
		},
		{
			name:       "token with negative line (edge case)",
			line:       -1,
			col:        -1,
			expectLine: -1,
			expectCol:  -1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := &Token{
				Line: tt.line,
				Col:  tt.col,
			}

			if token.Line != tt.expectLine {
				t.Errorf("Token.Line = %d, want %d", token.Line, tt.expectLine)
			}
			if token.Col != tt.expectCol {
				t.Errorf("Token.Col = %d, want %d", token.Col, tt.expectCol)
			}
		})
	}
}

// TestNewToken tests the NewToken constructor function
func TestNewToken(t *testing.T) {
	tests := []struct {
		name       string
		line       int
		col        int
		expectLine int
		expectCol  int
		expectNil  bool
	}{
		{
			name:       "create token at line 1, col 0",
			line:       1,
			col:        0,
			expectLine: 1,
			expectCol:  0,
			expectNil:  false,
		},
		{
			name:       "create token at line 5, col 10",
			line:       5,
			col:        10,
			expectLine: 5,
			expectCol:  10,
			expectNil:  false,
		},
		{
			name:       "create token at line 100, col 50",
			line:       100,
			col:        50,
			expectLine: 100,
			expectCol:  50,
			expectNil:  false,
		},
		{
			name:       "create token at line 0, col 0",
			line:       0,
			col:        0,
			expectLine: 0,
			expectCol:  0,
			expectNil:  false,
		},
		{
			name:       "create token with large line and column",
			line:       999999,
			col:        888888,
			expectLine: 999999,
			expectCol:  888888,
			expectNil:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := NewToken(tt.line, tt.col)

			if tt.expectNil && token != nil {
				t.Errorf("NewToken(%d, %d) expected nil, got non-nil", tt.line, tt.col)
			}

			if !tt.expectNil {
				if token == nil {
					t.Errorf("NewToken(%d, %d) returned nil, expected non-nil", tt.line, tt.col)
				} else {
					if token.Line != tt.expectLine {
						t.Errorf("NewToken(%d, %d).Line = %d, want %d", tt.line, tt.col, token.Line, tt.expectLine)
					}
					if token.Col != tt.expectCol {
						t.Errorf("NewToken(%d, %d).Col = %d, want %d", tt.line, tt.col, token.Col, tt.expectCol)
					}
				}
			}
		})
	}
}

// TestNewTokenReturnsPointer tests that NewToken returns a pointer
func TestNewTokenReturnsPointer(t *testing.T) {
	token1 := NewToken(1, 0)
	token2 := NewToken(1, 0)

	// Should return different pointers even with same values
	if token1 == token2 {
		t.Error("NewToken should return different pointer instances")
	}

	if token1 == nil {
		t.Error("NewToken returned nil pointer")
	}

	if token2 == nil {
		t.Error("NewToken returned nil pointer")
	}
}

// TestTokenFieldModification tests that token fields can be modified
func TestTokenFieldModification(t *testing.T) {
	token := NewToken(1, 5)

	if token.Line != 1 {
		t.Errorf("Initial Line should be 1, got %d", token.Line)
	}
	if token.Col != 5 {
		t.Errorf("Initial Col should be 5, got %d", token.Col)
	}

	// Modify fields
	token.Line = 10
	token.Col = 20

	if token.Line != 10 {
		t.Errorf("After modification, Line should be 10, got %d", token.Line)
	}
	if token.Col != 20 {
		t.Errorf("After modification, Col should be 20, got %d", token.Col)
	}
}

// TestTokenEquality tests comparing two tokens with same values
func TestTokenEquality(t *testing.T) {
	token1 := NewToken(5, 10)
	token2 := NewToken(5, 10)

	// Different pointer instances
	if token1 == token2 {
		t.Error("Different token instances should not be equal by pointer")
	}

	// But same values
	if token1.Line != token2.Line {
		t.Error("Tokens with same construction should have equal Line")
	}
	if token1.Col != token2.Col {
		t.Error("Tokens with same construction should have equal Col")
	}
}

// TestTokenCopy tests that token can be copied
func TestTokenCopy(t *testing.T) {
	original := NewToken(7, 3)
	copied := *original

	if copied.Line != original.Line {
		t.Errorf("Copied token Line = %d, want %d", copied.Line, original.Line)
	}
	if copied.Col != original.Col {
		t.Errorf("Copied token Col = %d, want %d", copied.Col, original.Col)
	}

	// Modify copy shouldn't affect original
	copied.Line = 99
	if original.Line != 7 {
		t.Error("Modifying copied token affected original")
	}
}

// TestTokenBoundaryValues tests boundary values
func TestTokenBoundaryValues(t *testing.T) {
	tests := []struct {
		name string
		line int
		col  int
	}{
		{"max int", 1<<31 - 1, 1<<31 - 1},
		{"min int", -(1 << 31), -(1 << 31)},
		{"max int32", 2147483647, 2147483647},
		{"min int32", -2147483648, -2147483648},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token := NewToken(tt.line, tt.col)

			if token.Line != tt.line {
				t.Errorf("Line = %d, want %d", token.Line, tt.line)
			}
			if token.Col != tt.col {
				t.Errorf("Col = %d, want %d", token.Col, tt.col)
			}
		})
	}
}

// TestTokenSequence tests creating multiple tokens in sequence
func TestTokenSequence(t *testing.T) {
	tokens := make([]*Token, 5)
	for i := 0; i < 5; i++ {
		tokens[i] = NewToken(i+1, i*2)
	}

	expectedLines := []int{1, 2, 3, 4, 5}
	expectedCols := []int{0, 2, 4, 6, 8}

	for i, token := range tokens {
		if token.Line != expectedLines[i] {
			t.Errorf("Token %d: Line = %d, want %d", i, token.Line, expectedLines[i])
		}
		if token.Col != expectedCols[i] {
			t.Errorf("Token %d: Col = %d, want %d", i, token.Col, expectedCols[i])
		}
	}
}

// TestTokenInSlice tests tokens in a slice
func TestTokenInSlice(t *testing.T) {
	tokenSlice := []*Token{
		NewToken(1, 0),
		NewToken(2, 5),
		NewToken(3, 10),
	}

	if len(tokenSlice) != 3 {
		t.Errorf("Slice length = %d, want 3", len(tokenSlice))
	}

	if tokenSlice[0].Line != 1 || tokenSlice[0].Col != 0 {
		t.Error("First token has wrong values")
	}
	if tokenSlice[1].Line != 2 || tokenSlice[1].Col != 5 {
		t.Error("Second token has wrong values")
	}
	if tokenSlice[2].Line != 3 || tokenSlice[2].Col != 10 {
		t.Error("Third token has wrong values")
	}
}

// TestTokenInMap tests tokens as map values
func TestTokenInMap(t *testing.T) {
	tokenMap := map[string]*Token{
		"first":  NewToken(1, 0),
		"second": NewToken(2, 5),
		"third":  NewToken(3, 10),
	}

	if len(tokenMap) != 3 {
		t.Errorf("Map size = %d, want 3", len(tokenMap))
	}

	if tokenMap["first"].Line != 1 {
		t.Error("First token Line is incorrect")
	}
	if tokenMap["second"].Col != 5 {
		t.Error("Second token Col is incorrect")
	}
	if tokenMap["third"].Line != 3 {
		t.Error("Third token Line is incorrect")
	}
}

// TestTokenNilCheck tests nil token handling
func TestTokenNilCheck(t *testing.T) {
	var nilToken *Token = nil

	if nilToken == nil {
		t.Log("Nil token is correctly nil")
	}

	token := NewToken(1, 2)
	if token == nil {
		t.Error("NewToken should never return nil")
	}
}

// BenchmarkNewToken benchmarks the NewToken constructor
func BenchmarkNewToken(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewToken(i, i*2)
	}
}

// BenchmarkTokenCreationAndAccess benchmarks creating and accessing token fields
func BenchmarkTokenCreationAndAccess(b *testing.B) {
	for i := 0; i < b.N; i++ {
		token := NewToken(i, i*2)
		_ = token.Line
		_ = token.Col
	}
}

// BenchmarkTokenInSlice benchmarks tokens in a slice
func BenchmarkTokenInSlice(b *testing.B) {
	tokens := make([]*Token, 100)
	for i := 0; i < 100; i++ {
		tokens[i] = NewToken(i, i*2)
	}

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, token := range tokens {
			_ = token.Line
			_ = token.Col
		}
	}
}
