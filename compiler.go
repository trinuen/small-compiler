package main

import (
	"errors"
	"fmt"
	"strings"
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

const (
	PROG    = "program"
	CALLEXP = "callExpression"
	NUMLIT  = "numberLiteral"
	EXPSTA  = "expressionStatement"
	IDEN    = "identifier"
)

// Source AST
type ASTNode struct {
	Type    string
	Literal string
	Name    string

	body     []*ASTNode
	srcParam []*ASTNode

	tempTransContext *[]*TargetASTNode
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

type Visitor map[string]func(node *ASTNode, parent *ASTNode)

func traverse(root *ASTNode, visitor Visitor) error {
	if root == nil {
		return errors.New("root is empty")
	}
	return traverseNode(root, nil, visitor)
}

func traverseArray(nodes []*ASTNode, parent *ASTNode, visitor Visitor) error {
	for _, node := range nodes {
		err := traverseNode(node, parent, visitor)
		if err != nil {
			return err
		}
	}
	return nil
}

func traverseNode(node *ASTNode, parent *ASTNode, visitor Visitor) error {
	if node == nil {
		return errors.New("nodes is empty")
	}

	if callback, ok := visitor[node.Type]; ok && callback != nil {
		callback(node, parent)
	}

	switch node.Type {
	case PROG:
		return traverseArray(node.body, node, visitor)
	case CALLEXP:
		return traverseArray(node.srcParam, node, visitor)
	case NUMLIT:
		return nil
	default:
		return fmt.Errorf("cannot traverse unknown node type %q", node.Type)
	}
}

// Target AST
type TargetASTNode struct {
	Type    string
	Literal string
	Name    string

	body       []*TargetASTNode
	callee     *TargetASTNode
	arguments  []*TargetASTNode
	expression *TargetASTNode
}

func numLitCallback(node *ASTNode, parent *ASTNode) {
	newNode := &TargetASTNode{Type: NUMLIT, Literal: node.Literal}
	*parent.tempTransContext = append(*parent.tempTransContext, newNode)
}
func callExpCallback(node *ASTNode, parent *ASTNode) {
	idenNode := &TargetASTNode{Type: IDEN, Name: node.Name}
	callNode := &TargetASTNode{Type: CALLEXP, callee: idenNode}
	node.tempTransContext = &callNode.arguments
	if parent.Type == CALLEXP {
		*parent.tempTransContext = append(*parent.tempTransContext, callNode)
	} else {
		statementNode := &TargetASTNode{
			Type:       EXPSTA,
			expression: callNode,
		}

		*parent.tempTransContext = append(
			*parent.tempTransContext,
			statementNode,
		)
	}
}

func transformer(sourceRoot *ASTNode) (*TargetASTNode, error) {
	if sourceRoot == nil {
		return nil, errors.New("source root is empty")
	}

	targetRoot := &TargetASTNode{Type: PROG}
	sourceRoot.tempTransContext = &targetRoot.body
	transformerCallbacks := Visitor{
		CALLEXP: callExpCallback,
		NUMLIT:  numLitCallback,
	}
	if err := traverse(sourceRoot, transformerCallbacks); err != nil {
		return nil, fmt.Errorf("cannot transform source AST: %w", err)
	}
	return targetRoot, nil
}

func codeGenerator(node *TargetASTNode) (string, error) {
	if node == nil {
		return "", errors.New("cannot generate code from a nil target node")
	}

	switch node.Type {
	case PROG:
		statements := make([]string, 0, len(node.body))
		for index, statement := range node.body {
			generated, err := codeGenerator(statement)
			if err != nil {
				return "", fmt.Errorf("cannot generate program statement %d: %w", index, err)
			}
			statements = append(statements, generated)
		}
		return strings.Join(statements, "\n"), nil

	case EXPSTA:
		if node.expression == nil {
			return "", errors.New("expression statement is missing its expression")
		}
		expression, err := codeGenerator(node.expression)
		if err != nil {
			return "", fmt.Errorf("cannot generate expression statement: %w", err)
		}
		return expression + ";", nil

	case CALLEXP:
		if node.callee == nil {
			return "", errors.New("call expression is missing its callee")
		}
		callee, err := codeGenerator(node.callee)
		if err != nil {
			return "", fmt.Errorf("cannot generate call callee: %w", err)
		}

		arguments := make([]string, 0, len(node.arguments))
		for index, argument := range node.arguments {
			generated, err := codeGenerator(argument)
			if err != nil {
				return "", fmt.Errorf("cannot generate call argument %d: %w", index, err)
			}
			arguments = append(arguments, generated)
		}
		return callee + "(" + strings.Join(arguments, ", ") + ")", nil

	case IDEN:
		if node.Name == "" {
			return "", errors.New("identifier name is empty")
		}
		return node.Name, nil

	case NUMLIT:
		if node.Literal == "" {
			return "", errors.New("number literal is empty")
		}
		return node.Literal, nil

	default:
		return "", fmt.Errorf("unknown target node type %q", node.Type)
	}
}

func compile(sourceText string) (string, error) {
	tokens, err := tokenizer(sourceText)
	if err != nil {
		return "", fmt.Errorf("cannot tokenize source: %w", err)
	}

	root, err := parse(tokens)
	if err != nil {
		return "", fmt.Errorf("cannot parse source: %w", err)
	}

	targetRoot, err := transformer(root)
	if err != nil {
		return "", fmt.Errorf("cannot transform source: %w", err)
	}

	generatedText, err := codeGenerator(targetRoot)
	if err != nil {
		return "", fmt.Errorf("cannot generate target code: %w", err)
	}

	return generatedText, nil
}