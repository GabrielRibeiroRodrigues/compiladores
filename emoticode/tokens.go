package main

type TokenType string

const (
	TokenIdentifier TokenType = "Identificador"
	TokenNumber     TokenType = "Numero"
	TokenString     TokenType = "String"
	TokenChar       TokenType = "Char"

	TokenIf    TokenType = "Se"
	TokenWhile TokenType = "Enquanto"
	TokenPrint TokenType = "Imprimir"
	TokenVar   TokenType = "Variavel"
	TokenConst TokenType = "Constante"
	TokenFunc  TokenType = "Funcao"
	TokenReturn TokenType = "Retorno"

	TokenLParen   TokenType = "AbreParenteses"
	TokenRParen   TokenType = "FechaParenteses"
	TokenComma    TokenType = "Virgula"
	TokenSemicolon TokenType = "PontoEVirgula"
	TokenAssign   TokenType = "Atribuicao"
	TokenPlus     TokenType = "Mais"
	TokenMinus    TokenType = "Menos"
	TokenStar     TokenType = "Multiplicacao"
	TokenSlash    TokenType = "Divisao"
	TokenEqual    TokenType = "Igual"
	TokenNotEqual TokenType = "Diferente"
	TokenLess     TokenType = "Menor"
	TokenLessEq   TokenType = "MenorIgual"
	TokenGreater  TokenType = "Maior"
	TokenGreaterEq TokenType = "MaiorIgual"
)

type Token struct {
	Type   TokenType
	Lexeme string
	Line   int
	Column int
}

type LexError struct {
	Message string
	Line    int
	Column  int
}

var emojiKeywords = map[string]TokenType{
	"❓": TokenIf,
	"🔁": TokenWhile,
	"📢": TokenPrint,
	"🧮": TokenVar,
	"📌": TokenConst,
	"🧩": TokenFunc,
	"↩️": TokenReturn,
}
