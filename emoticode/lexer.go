package main

import (
	"unicode"
)

const (
	maxIdentifierLen = 20
	maxNumberLen     = 15
)

type Lexer struct {
	input  []rune
	pos    int
	line   int
	column int
	tokens []Token
	errors []LexError
}

func NewLexer(source string) *Lexer {
	return &Lexer{
		input:  []rune(source),
		pos:    0,
		line:   1,
		column: 1,
	}
}

func (l *Lexer) Lex() ([]Token, []LexError) {
	for l.pos < len(l.input) {
		if l.skipWhitespaceAndComments() {
			continue
		}

		if l.pos >= len(l.input) {
			break
		}

		if l.matchEmojiKeyword() {
			continue
		}

		r := l.current()
		if isLetter(r) || r == '_' {
			l.lexIdentifier()
			continue
		}
		if unicode.IsDigit(r) {
			l.lexNumberOrMalformedIdentifier()
			continue
		}
		switch r {
		case '"':
			l.lexString()
		case '\'':
			l.lexChar()
		case '(':
			l.emitToken(TokenLParen, "(")
			l.advance()
		case ')':
			l.emitToken(TokenRParen, ")")
			l.advance()
		case ',':
			l.emitToken(TokenComma, ",")
			l.advance()
		case ';':
			l.emitToken(TokenSemicolon, ";")
			l.advance()
		case '+':
			l.emitToken(TokenPlus, "+")
			l.advance()
		case '-':
			l.emitToken(TokenMinus, "-")
			l.advance()
		case '*':
			l.emitToken(TokenStar, "*")
			l.advance()
		case '/':
			l.emitToken(TokenSlash, "/")
			l.advance()
		case '=':
			l.lexEquals()
		case '!':
			l.lexNotEquals()
		case '<':
			l.lexLess()
		case '>':
			l.lexGreater()
		case '.':
			l.addError("Numero mal formado", l.line, l.column)
			l.advance()
		case '{':
			l.addError("Comentario nao fechado", l.line, l.column)
			l.advance()
		default:
			l.addError("Simbolo nao pertencente ao conjunto de simbolos terminais da linguagem", l.line, l.column)
			l.advance()
		}
	}

	return l.tokens, l.errors
}

func (l *Lexer) skipWhitespaceAndComments() bool {
	consumed := false
	for l.pos < len(l.input) {
		r := l.current()
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' {
			l.advance()
			consumed = true
			continue
		}
		if r == '{' {
			startLine, startCol := l.line, l.column
			l.advance()
			for l.pos < len(l.input) && l.current() != '}' {
				l.advance()
			}
			if l.pos >= len(l.input) {
				l.addError("Comentario nao fechado", startLine, startCol)
				return true
			}
			l.advance()
			consumed = true
			continue
		}
		break
	}
	return consumed
}

func (l *Lexer) matchEmojiKeyword() bool {
	for lexeme, tokenType := range emojiKeywords {
		if l.matchString(lexeme) {
			l.emitToken(tokenType, lexeme)
			l.advanceN(len([]rune(lexeme)))
			return true
		}
	}
	return false
}

func (l *Lexer) lexIdentifier() {
	startLine, startCol := l.line, l.column
	start := l.pos
	l.advance()
	for l.pos < len(l.input) {
		r := l.current()
		if isLetter(r) || unicode.IsDigit(r) || r == '_' {
			l.advance()
			continue
		}
		break
	}
	if l.pos < len(l.input) && !isDelimiter(l.current()) {
		l.consumeUntilDelimiter()
		l.addError("Identificador mal formado", startLine, startCol)
		return
	}
	lexeme := string(l.input[start:l.pos])
	if len([]rune(lexeme)) > maxIdentifierLen {
		l.addError("Tamanho do identificador excedido", startLine, startCol)
		return
	}
	l.tokens = append(l.tokens, Token{Type: TokenIdentifier, Lexeme: lexeme, Line: startLine, Column: startCol})
}

func (l *Lexer) lexNumberOrMalformedIdentifier() {
	startLine, startCol := l.line, l.column
	start := l.pos
	for l.pos < len(l.input) && unicode.IsDigit(l.current()) {
		l.advance()
	}

	if l.pos < len(l.input) && (isLetter(l.current()) || l.current() == '_') {
		l.consumeUntilDelimiter()
		l.addError("Identificador mal formado", startLine, startCol)
		return
	}

	if l.pos < len(l.input) && l.current() == '.' {
		l.advance()
		if l.pos >= len(l.input) || !unicode.IsDigit(l.current()) {
			l.consumeUntilDelimiter()
			l.addError("Numero mal formado", startLine, startCol)
			return
		}
		for l.pos < len(l.input) && unicode.IsDigit(l.current()) {
			l.advance()
		}
	}

	lexeme := string(l.input[start:l.pos])
	if countDigits(lexeme) > maxNumberLen {
		l.addError("Tamanho excessivo do numero", startLine, startCol)
		return
	}
	l.tokens = append(l.tokens, Token{Type: TokenNumber, Lexeme: lexeme, Line: startLine, Column: startCol})
}

func (l *Lexer) lexString() {
	startLine, startCol := l.line, l.column
	startPos := l.pos
	l.advance()
	escaped := false
	for l.pos < len(l.input) {
		r := l.current()
		if r == '\n' || r == '\r' {
			l.addError("String mal formada", startLine, startCol)
			return
		}
		if !escaped && r == '"' {
			l.advance()
			lexeme := string(l.input[startPos:l.pos])
			l.tokens = append(l.tokens, Token{Type: TokenString, Lexeme: lexeme, Line: startLine, Column: startCol})
			return
		}
		if !escaped && r == '\\' {
			escaped = true
			l.advance()
			continue
		}
		escaped = false
		l.advance()
	}
	l.addError("String mal formada", startLine, startCol)
}

func (l *Lexer) lexChar() {
	startLine, startCol := l.line, l.column
	startPos := l.pos
	l.advance()
	if l.pos >= len(l.input) || l.current() == '\n' || l.current() == '\r' {
		l.addError("Char mal formado", startLine, startCol)
		return
	}
	if l.current() == '\\' {
		l.advance()
		if l.pos < len(l.input) {
			l.advance()
		}
	} else {
		l.advance()
	}
	if l.pos >= len(l.input) || l.current() != '\'' {
		l.addError("Char mal formado", startLine, startCol)
		return
	}
	l.advance()
	lexeme := string(l.input[startPos:l.pos])
	l.tokens = append(l.tokens, Token{Type: TokenChar, Lexeme: lexeme, Line: startLine, Column: startCol})
}

func (l *Lexer) lexEquals() {
	startLine, startCol := l.line, l.column
	l.advance()
	if l.pos < len(l.input) && l.current() == '=' {
		l.emitToken(TokenEqual, "==")
		l.advance()
		return
	}
	l.tokens = append(l.tokens, Token{Type: TokenAssign, Lexeme: "=", Line: startLine, Column: startCol})
}

func (l *Lexer) lexNotEquals() {
	startLine, startCol := l.line, l.column
	l.advance()
	if l.pos < len(l.input) && l.current() == '=' {
		l.emitToken(TokenNotEqual, "!=")
		l.advance()
		return
	}
	l.addError("Simbolo nao pertencente ao conjunto de simbolos terminais da linguagem", startLine, startCol)
}

func (l *Lexer) lexLess() {
	startLine, startCol := l.line, l.column
	l.advance()
	if l.pos < len(l.input) && l.current() == '=' {
		l.emitToken(TokenLessEq, "<=")
		l.advance()
		return
	}
	l.tokens = append(l.tokens, Token{Type: TokenLess, Lexeme: "<", Line: startLine, Column: startCol})
}

func (l *Lexer) lexGreater() {
	startLine, startCol := l.line, l.column
	l.advance()
	if l.pos < len(l.input) && l.current() == '=' {
		l.emitToken(TokenGreaterEq, ">=")
		l.advance()
		return
	}
	l.tokens = append(l.tokens, Token{Type: TokenGreater, Lexeme: ">", Line: startLine, Column: startCol})
}

func (l *Lexer) emitToken(tokenType TokenType, lexeme string) {
	l.tokens = append(l.tokens, Token{Type: tokenType, Lexeme: lexeme, Line: l.line, Column: l.column})
}

func (l *Lexer) addError(message string, line, column int) {
	l.errors = append(l.errors, LexError{Message: message, Line: line, Column: column})
}

func (l *Lexer) advance() {
	if l.pos >= len(l.input) {
		return
	}
	if l.input[l.pos] == '\n' {
		l.line++
		l.column = 1
	} else {
		l.column++
	}
	l.pos++
}

func (l *Lexer) advanceN(n int) {
	for i := 0; i < n; i++ {
		l.advance()
	}
}

func (l *Lexer) current() rune {
	return l.input[l.pos]
}

func (l *Lexer) matchString(s string) bool {
	runes := []rune(s)
	if l.pos+len(runes) > len(l.input) {
		return false
	}
	for i, r := range runes {
		if l.input[l.pos+i] != r {
			return false
		}
	}
	return true
}

func (l *Lexer) consumeUntilDelimiter() {
	for l.pos < len(l.input) {
		r := l.current()
		if isDelimiter(r) {
			return
		}
		l.advance()
	}
}

func isDelimiter(r rune) bool {
	if unicode.IsSpace(r) {
		return true
	}
	switch r {
	case '(', ')', ',', ';', '+', '-', '*', '/', '=', '<', '>', '!', '"', '\'', '{', '}':
		return true
	}
	return false
}

func isLetter(r rune) bool {
	return unicode.IsLetter(r)
}

func countDigits(s string) int {
	count := 0
	for _, r := range s {
		if unicode.IsDigit(r) {
			count++
		}
	}
	return count
}

