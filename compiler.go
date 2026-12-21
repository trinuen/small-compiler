package main

import (
	"fmt"
)

// Tokenizer/Lexer
const (
	OPAREN = "oparen"
	CPAREN = "cparen"
	NUM    = "num"
	NAME   = "name"
)

type Token struct {
	Type    string
	Literal string
}

func NewToken(ch string, tokenType string) Token {
	return Token{Type: tokenType, Literal: ch}
}

func isNumber(ch byte) bool {
	return ch >= '0' && ch <= '9'
}
func isLetter(ch byte) bool {
	return (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func getName(start int, input string) (string, int) {
	end := start
	for end < len(input) && isLetter(input[end]) {
		end++
	}
	return input[start:end], end
}

func getNumber(start int, input string) (string, int) {
	end := start
	for end < len(input) && isNumber(input[end]) {
		end++
	}
	return input[start:end], end
}

func tokenizer(input string) ([]Token, error) {
	tokens := []Token{}
	cursor := 0
	for cursor < len(input) {
		ch := input[cursor]
		//check bracket
		if ch == '(' {
			token := NewToken(string(ch), OPAREN)
			tokens = append(tokens, token)

		} else if ch == ')' {
			token := NewToken(string(ch), CPAREN)
			tokens = append(tokens, token)

		} else if isNumber(byte(ch)) { //check numbers
			name, temp := getNumber(cursor, input)
			cursor = temp
			token := NewToken(name, NUM)
			tokens = append(tokens, token)
			continue

		} else if isLetter(byte(ch)) { //check name
			name, temp := getName(cursor, input)
			cursor = temp
			token := NewToken(name, NAME)
			tokens = append(tokens, token)
			continue

		} else if ch == ' ' {
			cursor++
			continue
		} else {
			return nil, fmt.Errorf("invalid character %q at byte %d", ch, cursor)
		}
		cursor++

	}

	return tokens, nil
}

// AST
const (
	PROG    = "prog"
	CALLEXP = "callExp"
	NUMLIT  = "numLit"
)

type ASTNode struct {
	Type    string
	Literal string
	Name    string

	body      []*ASTNode
	srcParam  []*ASTNode
	tarCallee []*ASTNode

	tarArg    *ASTNode
	wrappedEx *ASTNode

	tempTransContext string
}

type Parser struct {
	tokens []Token
	cursor int
}

func (parser *Parser) parseExpression() (*ASTNode, error) {
	token, err := parser.currentToken()
	if err != nil {
		return nil, fmt.Errorf("cannot parse expression: %w", err)
	}

	switch token.Type {
	case NUM:
		return parser.parseNumber()
	case OPAREN:
		return parser.parseCall()
	case NAME:
		return nil, fmt.Errorf("unexpected standalone name %q", token.Literal)
	case CPAREN:
		return nil, fmt.Errorf("unexpected closing parenthesis at token index %d", parser.cursor)
	default:
		return nil, fmt.Errorf("unexpected token type %q at token index %d", token.Type, parser.cursor)
	}
}

func (parser *Parser) parseNumber() (*ASTNode, error) {
	token, err := parser.currentToken()
	if err != nil {
		return nil, fmt.Errorf("cannot parse number: %w", err)
	}
	if token.Type != NUM {
		return nil, fmt.Errorf("expected number, got token type %q", token.Type)
	}

	parser.advance()
	return &ASTNode{Type: NUMLIT, Literal: token.Literal}, nil
}

func (parser *Parser) parseCall() (*ASTNode, error) {
	opening, err := parser.currentToken()
	if err != nil {
		return nil, fmt.Errorf("cannot parse call: %w", err)
	}
	if opening.Type != OPAREN {
		return nil, fmt.Errorf("expected opening parenthesis, got token type %q", opening.Type)
	}
	parser.advance()

	name, err := parser.currentToken()
	if err != nil {
		return nil, fmt.Errorf("expected function name after opening parenthesis: %w", err)
	}
	if name.Type != NAME {
		return nil, fmt.Errorf("expected function name after opening parenthesis, got %q", name.Literal)
	}
	parser.advance()

	node := &ASTNode{Type: CALLEXP, Name: name.Literal}
	for {
		token, err := parser.currentToken()
		if err != nil {
			return nil, fmt.Errorf("unterminated call %q: expected closing parenthesis: %w", node.Name, err)
		}
		if token.Type == CPAREN {
			parser.advance()
			return node, nil
		}

		argument, err := parser.parseExpression()
		if err != nil {
			return nil, fmt.Errorf("cannot parse argument of call %q: %w", node.Name, err)
		}
		node.srcParam = append(node.srcParam, argument)
	}
}

func (parser *Parser) currentToken() (Token, error) {
	if parser.cursor >= len(parser.tokens) {
		return Token{}, fmt.Errorf("unexpected end of input at token index %d", parser.cursor)
	}
	return parser.tokens[parser.cursor], nil
}

func (parser *Parser) advance() {
	parser.cursor++
}

func parse(tokens []Token) (*ASTNode, error) {
	root := &ASTNode{Type: PROG}
	parser := Parser{tokens: tokens, cursor: 0}
	for parser.cursor < len(tokens) {
		node, err := parser.parseExpression()
		if err != nil {
			return nil, err
		}
		root.body = append(root.body, node)
	}
	return root, nil
}
