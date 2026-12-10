// Package xslint provides lexing and parsing for Age of Empires II XS scripts.
package xslint

import (
	"fmt"
	"strings"
	"text/scanner"
)

// TokenType is the type of a lexical token.
type TokenType int

const (
	TokenEOF TokenType = iota
	TokenError
	TokenIdent
	TokenInt
	TokenFloat
	TokenString
	TokenKeyword // int, void, bool, float, string, const, if, else, while, for, etc.
	TokenPlus
	TokenMinus
	TokenStar
	TokenSlash
	TokenPercent
	TokenEqual
	TokenEqualEqual
	TokenNotEqual
	TokenLess
	TokenLessEqual
	TokenGreater
	TokenGreaterEqual
	TokenAnd
	TokenOr
	TokenNot
	TokenAmpersand
	TokenPipe
	TokenCaret
	TokenLeftShift
	TokenRightShift
	TokenLeftParen
	TokenRightParen
	TokenLeftBrace
	TokenRightBrace
	TokenLeftBracket
	TokenRightBracket
	TokenSemicolon
	TokenComma
	TokenDot
)

var tokenNames = map[TokenType]string{
	TokenEOF:           "EOF",
	TokenError:         "ERROR",
	TokenIdent:         "IDENT",
	TokenInt:           "INT",
	TokenFloat:         "FLOAT",
	TokenString:        "STRING",
	TokenKeyword:       "KEYWORD",
	TokenPlus:          "+",
	TokenMinus:         "-",
	TokenStar:          "*",
	TokenSlash:         "/",
	TokenPercent:       "%",
	TokenEqual:         "=",
	TokenEqualEqual:    "==",
	TokenNotEqual:      "!=",
	TokenLess:          "<",
	TokenLessEqual:     "<=",
	TokenGreater:       ">",
	TokenGreaterEqual:  ">=",
	TokenAnd:           "&&",
	TokenOr:            "||",
	TokenNot:           "!",
	TokenAmpersand:     "&",
	TokenPipe:          "|",
	TokenCaret:         "^",
	TokenLeftShift:     "<<",
	TokenRightShift:    ">>",
	TokenLeftParen:     "(",
	TokenRightParen:    ")",
	TokenLeftBrace:     "{",
	TokenRightBrace:    "}",
	TokenLeftBracket:   "[",
	TokenRightBracket:  "]",
	TokenSemicolon:     ";",
	TokenComma:         ",",
	TokenDot:           ".",
}

// Token represents a lexical token with its value and location.
type Token struct {
	Type   TokenType
	Value  string
	Line   int
	Column int
	Path   string
}

func (t Token) String() string {
	if t.Type == TokenEOF {
		return fmt.Sprintf("%s:%d:%d: EOF", t.Path, t.Line, t.Column)
	}
	name := tokenNames[t.Type]
	if name == "" {
		name = fmt.Sprintf("Token(%d)", t.Type)
	}
	if t.Value != "" {
		return fmt.Sprintf("%s:%d:%d: %s %q", t.Path, t.Line, t.Column, name, t.Value)
	}
	return fmt.Sprintf("%s:%d:%d: %s", t.Path, t.Line, t.Column, name)
}

// Lexer tokenizes XS source code.
type Lexer struct {
	src    string
	path   string
	sc     scanner.Scanner
	errors []Error
}

// NewLexer creates a new lexer for the given source.
func NewLexer(src, path string) *Lexer {
	sc := scanner.Scanner{}
	sc.Init(strings.NewReader(src))
	sc.Filename = path

	return &Lexer{
		src:  src,
		path: path,
		sc:   sc,
	}
}

// Tokenize reads all tokens from the source and returns them, or errors if lexing fails.
func (l *Lexer) Tokenize() ([]Token, []Error) {
	var tokens []Token

	for {
		tok := l.next()
		tokens = append(tokens, tok)
		if tok.Type == TokenEOF || tok.Type == TokenError {
			break
		}
	}

	if len(l.errors) > 0 {
		return nil, l.errors
	}

	return tokens, nil
}

func (l *Lexer) next() Token {
	ch := l.sc.Next()

	// Skip whitespace.
	for ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' {
		ch = l.sc.Next()
	}

	pos := l.sc.Pos()
	line := pos.Line
	col := pos.Column

	switch ch {
	case scanner.EOF:
		return Token{Type: TokenEOF, Line: line, Column: col, Path: l.path}

	case '(':
		return Token{Type: TokenLeftParen, Value: "(", Line: line, Column: col, Path: l.path}
	case ')':
		return Token{Type: TokenRightParen, Value: ")", Line: line, Column: col, Path: l.path}
	case '{':
		return Token{Type: TokenLeftBrace, Value: "{", Line: line, Column: col, Path: l.path}
	case '}':
		return Token{Type: TokenRightBrace, Value: "}", Line: line, Column: col, Path: l.path}
	case '[':
		return Token{Type: TokenLeftBracket, Value: "[", Line: line, Column: col, Path: l.path}
	case ']':
		return Token{Type: TokenRightBracket, Value: "]", Line: line, Column: col, Path: l.path}
	case ';':
		return Token{Type: TokenSemicolon, Value: ";", Line: line, Column: col, Path: l.path}
	case ',':
		return Token{Type: TokenComma, Value: ",", Line: line, Column: col, Path: l.path}
	case '.':
		return Token{Type: TokenDot, Value: ".", Line: line, Column: col, Path: l.path}

	case '/':
		// Check for comment or division.
		peek := l.sc.Peek()
		if peek == '/' {
			// Single-line comment: skip to end of line.
			l.sc.Next() // consume second /
			for ch := l.sc.Next(); ch != '\n' && ch != scanner.EOF; ch = l.sc.Next() {
			}
			return l.next()
		} else if peek == '*' {
			// Multi-line comment.
			l.sc.Next() // consume *
			for {
				ch := l.sc.Next()
				if ch == scanner.EOF {
					l.error(line, col, "unterminated comment")
					return Token{Type: TokenError, Line: line, Column: col, Path: l.path}
				}
				if ch == '*' && l.sc.Peek() == '/' {
					l.sc.Next() // consume /
					break
				}
			}
			return l.next()
		}
		return Token{Type: TokenSlash, Value: "/", Line: line, Column: col, Path: l.path}

	case '+':
		return Token{Type: TokenPlus, Value: "+", Line: line, Column: col, Path: l.path}
	case '-':
		return Token{Type: TokenMinus, Value: "-", Line: line, Column: col, Path: l.path}
	case '*':
		return Token{Type: TokenStar, Value: "*", Line: line, Column: col, Path: l.path}
	case '%':
		return Token{Type: TokenPercent, Value: "%", Line: line, Column: col, Path: l.path}

	case '=':
		if l.sc.Peek() == '=' {
			l.sc.Next()
			return Token{Type: TokenEqualEqual, Value: "==", Line: line, Column: col, Path: l.path}
		}
		return Token{Type: TokenEqual, Value: "=", Line: line, Column: col, Path: l.path}

	case '!':
		if l.sc.Peek() == '=' {
			l.sc.Next()
			return Token{Type: TokenNotEqual, Value: "!=", Line: line, Column: col, Path: l.path}
		}
		return Token{Type: TokenNot, Value: "!", Line: line, Column: col, Path: l.path}

	case '<':
		peek := l.sc.Peek()
		if peek == '=' {
			l.sc.Next()
			return Token{Type: TokenLessEqual, Value: "<=", Line: line, Column: col, Path: l.path}
		} else if peek == '<' {
			l.sc.Next()
			return Token{Type: TokenLeftShift, Value: "<<", Line: line, Column: col, Path: l.path}
		}
		return Token{Type: TokenLess, Value: "<", Line: line, Column: col, Path: l.path}

	case '>':
		peek := l.sc.Peek()
		if peek == '=' {
			l.sc.Next()
			return Token{Type: TokenGreaterEqual, Value: ">=", Line: line, Column: col, Path: l.path}
		} else if peek == '>' {
			l.sc.Next()
			return Token{Type: TokenRightShift, Value: ">>", Line: line, Column: col, Path: l.path}
		}
		return Token{Type: TokenGreater, Value: ">", Line: line, Column: col, Path: l.path}

	case '&':
		if l.sc.Peek() == '&' {
			l.sc.Next()
			return Token{Type: TokenAnd, Value: "&&", Line: line, Column: col, Path: l.path}
		}
		return Token{Type: TokenAmpersand, Value: "&", Line: line, Column: col, Path: l.path}

	case '|':
		if l.sc.Peek() == '|' {
			l.sc.Next()
			return Token{Type: TokenOr, Value: "||", Line: line, Column: col, Path: l.path}
		}
		return Token{Type: TokenPipe, Value: "|", Line: line, Column: col, Path: l.path}

	case '^':
		return Token{Type: TokenCaret, Value: "^", Line: line, Column: col, Path: l.path}

	case '"':
		// String literal.
		var value strings.Builder
		value.WriteByte('"')
		for {
			ch := l.sc.Next()
			value.WriteRune(ch)
			if ch == '"' {
				break
			}
			if ch == scanner.EOF || ch == '\n' {
				l.error(line, col, "unterminated string")
				return Token{Type: TokenError, Line: line, Column: col, Path: l.path}
			}
		}
		return Token{Type: TokenString, Value: value.String(), Line: line, Column: col, Path: l.path}

	default:
		// Identifier, keyword, or number.
		if isLetter(ch) {
			var value strings.Builder
			value.WriteRune(ch)
			for {
				ch := l.sc.Peek()
				if !isLetter(ch) && !isDigit(ch) && ch != '_' {
					break
				}
				l.sc.Next()
				value.WriteRune(ch)
			}
			text := value.String()
			if isKeyword(text) {
				return Token{Type: TokenKeyword, Value: text, Line: line, Column: col, Path: l.path}
			}
			return Token{Type: TokenIdent, Value: text, Line: line, Column: col, Path: l.path}
		} else if isDigit(ch) {
			var value strings.Builder
			value.WriteRune(ch)
			for {
				ch := l.sc.Peek()
				if !isDigit(ch) && ch != '.' {
					break
				}
				if ch == '.' {
					// Check if it's part of a number or a separate dot token.
					l.sc.Next()
					value.WriteRune(ch)
					// Read digits after dot.
					for isDigit(l.sc.Peek()) {
						l.sc.Next()
						value.WriteRune(l.sc.Peek())
					}
					break
				}
				l.sc.Next()
				value.WriteRune(ch)
			}
			text := value.String()
			if strings.Contains(text, ".") {
				return Token{Type: TokenFloat, Value: text, Line: line, Column: col, Path: l.path}
			}
			return Token{Type: TokenInt, Value: text, Line: line, Column: col, Path: l.path}
		}

		l.error(line, col, fmt.Sprintf("unexpected character %q", ch))
		return Token{Type: TokenError, Line: line, Column: col, Path: l.path}
	}
}

func (l *Lexer) error(line, col int, msg string) {
	l.errors = append(l.errors, Error{
		Path:    l.path,
		Line:    line,
		Message: msg,
	})
}

func isLetter(ch rune) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || ch == '_'
}

func isDigit(ch rune) bool {
	return ch >= '0' && ch <= '9'
}

var keywords = map[string]bool{
	"int":      true,
	"void":     true,
	"bool":     true,
	"float":    true,
	"string":   true,
	"const":    true,
	"if":       true,
	"else":     true,
	"while":    true,
	"for":      true,
	"switch":   true,
	"case":     true,
	"default":  true,
	"return":   true,
	"break":    true,
	"continue": true,
	"true":     true,
	"false":    true,
	"extern":   true,
}

func isKeyword(text string) bool {
	return keywords[text]
}
