package xslint

import (
	"fmt"
)

// Error represents a linting error with file location.
type Error struct {
	Path    string
	Line    int
	Message string
}

func (e Error) String() string {
	return fmt.Sprintf("%s:%d: %s", e.Path, e.Line, e.Message)
}

// Parser is a simple parser for XS.
type Parser struct {
	tokens []Token
	pos    int
	path   string
	errors []Error
}

// NewParser creates a new parser for the given tokens.
func NewParser(tokens []Token, path string) *Parser {
	return &Parser{
		tokens: tokens,
		path:   path,
	}
}

// Parse parses the entire program and returns errors if any.
func (p *Parser) Parse() []Error {
	for !p.isAtEnd() {
		p.parseDeclaration()
	}
	return p.errors
}

func (p *Parser) parseDeclaration() {
	if p.isAtEnd() {
		return
	}

	// Skip to next semicolon or brace.
	for !p.isAtEnd() {
		tok := p.peek()

		// Function declaration.
		if p.check(TokenLeftParen) {
			p.advance()
			p.parseParameters()
			if !p.match(TokenRightParen) {
				p.error(tok.Line, "expected ) after parameters")
			}

			// Body.
			if p.match(TokenLeftBrace) {
				p.parseBlock()
			} else if p.match(TokenSemicolon) {
				// Forward decl.
			} else {
				p.error(tok.Line, "expected { or ;")
			}
			return
		}

		// Return statement check.
		if p.check(TokenKeyword) && p.peek().Value == "return" {
			p.advance()
			if !p.check(TokenSemicolon) && !p.check(TokenLeftParen) {
				p.error(tok.Line, "return value must be wrapped in parentheses: return (value);")
			}
		}

		// Block.
		if p.match(TokenLeftBrace) {
			p.parseBlock()
			return
		}

		// End of declaration.
		if p.match(TokenSemicolon) {
			return
		}

		p.advance()
	}
}

func (p *Parser) parseParameters() {
	for !p.check(TokenRightParen) && !p.isAtEnd() {
		p.advance()
		if p.match(TokenComma) {
			// Continue to next parameter.
		}
	}
}

func (p *Parser) parseBlock() {
	braceDepth := 1
	for braceDepth > 0 && !p.isAtEnd() {
		tok := p.peek()

		// Return statement check.
		if p.check(TokenKeyword) && tok.Value == "return" {
			p.advance()
			if !p.check(TokenSemicolon) && !p.check(TokenLeftParen) {
				p.error(tok.Line, "return value must be wrapped in parentheses: return (value);")
			}
		}

		if p.match(TokenLeftBrace) {
			braceDepth++
		} else if p.match(TokenRightBrace) {
			braceDepth--
		} else {
			p.advance()
		}
	}

	if braceDepth != 0 {
		p.error(p.previous().Line, "unclosed braces")
	}
}

// Helper methods.

func (p *Parser) match(types ...TokenType) bool {
	for _, t := range types {
		if p.check(t) {
			p.advance()
			return true
		}
	}
	return false
}

func (p *Parser) check(t TokenType) bool {
	if p.isAtEnd() {
		return false
	}
	return p.peek().Type == t
}

func (p *Parser) advance() Token {
	if !p.isAtEnd() {
		p.pos++
	}
	return p.previous()
}

func (p *Parser) isAtEnd() bool {
	return p.peek().Type == TokenEOF
}

func (p *Parser) peek() Token {
	if p.pos < len(p.tokens) {
		return p.tokens[p.pos]
	}
	return p.tokens[len(p.tokens)-1]
}

func (p *Parser) previous() Token {
	return p.tokens[p.pos-1]
}

func (p *Parser) error(line int, format string, args ...interface{}) {
	msg := fmt.Sprintf(format, args...)
	p.errors = append(p.errors, Error{
		Path:    p.path,
		Line:    line,
		Message: msg,
	})
}

// Check parses and validates an XS script. It returns a list of errors, or nil if valid.
func Check(src, path string) []Error {
	lexer := NewLexer(src, path)
	tokens, lexErrors := lexer.Tokenize()
	if len(lexErrors) > 0 {
		return lexErrors
	}

	parser := NewParser(tokens, path)
	return parser.Parse()
}
