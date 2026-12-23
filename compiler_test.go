package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
)

func TestTokenizerCheckpoint(t *testing.T) {
	input := "(add 2 (subtract 40 12))"

	want := []Token{
		{Type: OPAREN, Literal: "("},
		{Type: NAME, Literal: "add"},
		{Type: NUM, Literal: "2"},
		{Type: OPAREN, Literal: "("},
		{Type: NAME, Literal: "subtract"},
		{Type: NUM, Literal: "40"},
		{Type: NUM, Literal: "12"},
		{Type: CPAREN, Literal: ")"},
		{Type: CPAREN, Literal: ")"},
	}

	got, err := tokenizer(input)
	if err != nil {
		t.Fatalf("tokenizer(%q) returned an unexpected error: %v", input, err)
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("tokenizer(%q)\n got: %#v\nwant: %#v", input, got, want)
	}
}

func TestTraverseDepthFirstWithParents(t *testing.T) {
	tokens, err := tokenizer("(add 2 (subtract 4 2))")
	if err != nil {
		t.Fatalf("tokenizer returned an unexpected error: %v", err)
	}
	root, err := parse(tokens)
	if err != nil {
		t.Fatalf("parse returned an unexpected error: %v", err)
	}

	describe := func(node *ASTNode) string {
		switch node.Type {
		case PROG:
			return "Program"
		case CALLEXP:
			return "Call " + node.Name
		case NUMLIT:
			return "Number " + node.Literal
		default:
			return "Unknown"
		}
	}

	visits := []string{}
	record := func(node *ASTNode, parent *ASTNode) {
		parentDescription := "nil"
		if parent != nil {
			parentDescription = describe(parent)
		}
		visits = append(visits, fmt.Sprintf("%s parent=%s", describe(node), parentDescription))
	}

	visitor := Visitor{
		PROG:    record,
		CALLEXP: record,
		NUMLIT:  record,
	}
	if err := traverse(root, visitor); err != nil {
		t.Fatalf("traverse returned an unexpected error: %v", err)
	}

	want := []string{
		"Program parent=nil",
		"Call add parent=Program",
		"Number 2 parent=Call add",
		"Call subtract parent=Call add",
		"Number 4 parent=Call subtract",
		"Number 2 parent=Call subtract",
	}
	if !reflect.DeepEqual(visits, want) {
		t.Errorf("traversal order and parents\n got: %#v\nwant: %#v", visits, want)
	}
}

func TestTraverseSkipsMissingCallbacks(t *testing.T) {
	root := &ASTNode{
		Type: PROG,
		body: []*ASTNode{
			{
				Type: CALLEXP,
				Name: "add",
				srcParam: []*ASTNode{
					{Type: NUMLIT, Literal: "1"},
					{Type: NUMLIT, Literal: "2"},
				},
			},
		},
	}

	visitedNumbers := []string{}
	visitor := Visitor{
		NUMLIT: func(node *ASTNode, parent *ASTNode) {
			visitedNumbers = append(visitedNumbers, node.Literal)
		},
	}
	if err := traverse(root, visitor); err != nil {
		t.Fatalf("traverse returned an unexpected error: %v", err)
	}

	want := []string{"1", "2"}
	if !reflect.DeepEqual(visitedNumbers, want) {
		t.Errorf("visited numbers = %#v; want %#v", visitedNumbers, want)
	}
}

func TestTransformerNestedCall(t *testing.T) {
	tokens, err := tokenizer("(add 2 (subtract 4 2))")
	if err != nil {
		t.Fatalf("tokenizer returned an unexpected error: %v", err)
	}
	sourceRoot, err := parse(tokens)
	if err != nil {
		t.Fatalf("parse returned an unexpected error: %v", err)
	}

	got, err := transformer(sourceRoot)
	if err != nil {
		t.Fatalf("transformer returned an unexpected error: %v", err)
	}

	want := &TargetASTNode{
		Type: PROG,
		body: []*TargetASTNode{
			{
				Type: EXPSTA,
				expression: &TargetASTNode{
					Type:   CALLEXP,
					callee: &TargetASTNode{Type: IDEN, Name: "add"},
					arguments: []*TargetASTNode{
						{Type: NUMLIT, Literal: "2"},
						{
							Type:   CALLEXP,
							callee: &TargetASTNode{Type: IDEN, Name: "subtract"},
							arguments: []*TargetASTNode{
								{Type: NUMLIT, Literal: "4"},
								{Type: NUMLIT, Literal: "2"},
							},
						},
					},
				},
			},
		},
	}

	if !reflect.DeepEqual(got, want) {
		t.Errorf("transformed target AST\n got: %#v\nwant: %#v", got, want)
	}
}

func TestTransformerErrors(t *testing.T) {
	t.Run("nil source root", func(t *testing.T) {
		if _, err := transformer(nil); err == nil {
			t.Fatal("transformer(nil) returned no error; want an error")
		}
	})

	t.Run("unknown source node", func(t *testing.T) {
		sourceRoot := &ASTNode{
			Type: PROG,
			body: []*ASTNode{{Type: "unknown"}},
		}
		if _, err := transformer(sourceRoot); err == nil {
			t.Fatal("transformer with an unknown source node returned no error; want an error")
		}
	})
}

func TestCodeGenerator(t *testing.T) {
	identifier := func(name string) *TargetASTNode {
		return &TargetASTNode{Type: IDEN, Name: name}
	}
	number := func(value string) *TargetASTNode {
		return &TargetASTNode{Type: NUMLIT, Literal: value}
	}
	call := func(name string, arguments ...*TargetASTNode) *TargetASTNode {
		return &TargetASTNode{
			Type:      CALLEXP,
			callee:    identifier(name),
			arguments: arguments,
		}
	}
	statement := func(expression *TargetASTNode) *TargetASTNode {
		return &TargetASTNode{Type: EXPSTA, expression: expression}
	}

	tests := []struct {
		name string
		node *TargetASTNode
		want string
	}{
		{
			name: "number literal",
			node: number("42"),
			want: "42",
		},
		{
			name: "identifier",
			node: identifier("add"),
			want: "add",
		},
		{
			name: "call with no arguments",
			node: call("run"),
			want: "run()",
		},
		{
			name: "call with two arguments",
			node: call("add", number("1"), number("2")),
			want: "add(1, 2)",
		},
		{
			name: "nested expression statement",
			node: statement(
				call("add", number("2"), call("subtract", number("4"), number("1"))),
			),
			want: "add(2, subtract(4, 1));",
		},
		{
			name: "multiple program statements",
			node: &TargetASTNode{
				Type: PROG,
				body: []*TargetASTNode{
					statement(call("add", number("1"), number("2"))),
					statement(call("run")),
				},
			},
			want: "add(1, 2);\nrun();",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := codeGenerator(tt.node)
			if err != nil {
				t.Fatalf("codeGenerator returned an unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("codeGenerator() = %q; want %q", got, tt.want)
			}
		})
	}
}

func TestCodeGeneratorErrors(t *testing.T) {
	tests := []struct {
		name string
		node *TargetASTNode
	}{
		{name: "nil node", node: nil},
		{name: "unknown node", node: &TargetASTNode{Type: "unknown"}},
		{name: "statement without expression", node: &TargetASTNode{Type: EXPSTA}},
		{name: "call without callee", node: &TargetASTNode{Type: CALLEXP}},
		{name: "empty identifier", node: &TargetASTNode{Type: IDEN}},
		{name: "empty number", node: &TargetASTNode{Type: NUMLIT}},
		{
			name: "nil program statement",
			node: &TargetASTNode{Type: PROG, body: []*TargetASTNode{nil}},
		},
		{
			name: "nil call argument",
			node: &TargetASTNode{
				Type:      CALLEXP,
				callee:    &TargetASTNode{Type: IDEN, Name: "add"},
				arguments: []*TargetASTNode{nil},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := codeGenerator(tt.node); err == nil {
				t.Fatal("codeGenerator returned no error; want an error")
			}
		})
	}
}

func TestCompile(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
	}{
		{
			name:   "simple call",
			source: "(add 1 2)",
			want:   "add(1, 2);",
		},
		{
			name:   "nested call",
			source: "(add 2 (subtract 4 1))",
			want:   "add(2, subtract(4, 1));",
		},
		{
			name:   "call without arguments",
			source: "(run)",
			want:   "run();",
		},
		{
			name:   "multiple statements",
			source: "(add 1 2) (subtract 8 3)",
			want:   "add(1, 2);\nsubtract(8, 3);",
		},
		{
			name:   "empty program",
			source: "",
			want:   "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := compile(tt.source)
			if err != nil {
				t.Fatalf("compile(%q) returned an unexpected error: %v", tt.source, err)
			}
			if got != tt.want {
				t.Errorf("compile(%q) = %q; want %q", tt.source, got, tt.want)
			}
		})
	}
}

func TestCompileErrors(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantStage string
	}{
		{
			name:      "tokenizer error",
			source:    "(add 1 @)",
			wantStage: "cannot tokenize source",
		},
		{
			name:      "parser error",
			source:    "(add 1",
			wantStage: "cannot parse source",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := compile(tt.source)
			if err == nil {
				t.Fatalf("compile(%q) returned no error; want an error", tt.source)
			}
			if !strings.Contains(err.Error(), tt.wantStage) {
				t.Errorf("compile(%q) error = %q; want it to contain %q", tt.source, err, tt.wantStage)
			}
		})
	}
}

func TestTokenizerTokenAtEndOfInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []Token
	}{
		{
			name:  "name reaches end of input",
			input: "add",
			want:  []Token{{Type: NAME, Literal: "add"}},
		},
		{
			name:  "number reaches end of input",
			input: "123",
			want:  []Token{{Type: NUM, Literal: "123"}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tokenizer(tt.input)
			if err != nil {
				t.Fatalf("tokenizer(%q) returned an unexpected error: %v", tt.input, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("tokenizer(%q)\n got: %#v\nwant: %#v", tt.input, got, tt.want)
			}
		})
	}
}

func TestParserCases(t *testing.T) {
	number := func(value string) *ASTNode {
		return &ASTNode{Type: NUMLIT, Literal: value}
	}
	call := func(name string, params ...*ASTNode) *ASTNode {
		return &ASTNode{Type: CALLEXP, Name: name, srcParam: params}
	}
	program := func(expressions ...*ASTNode) *ASTNode {
		return &ASTNode{Type: PROG, body: expressions}
	}

	tests := []struct {
		name    string
		input   string
		tokens  []Token
		want    *ASTNode
		wantErr bool
	}{
		{
			name:  "simple call",
			input: "(add 1 2)",
			want:  program(call("add", number("1"), number("2"))),
		},
		{
			name:  "call with no parameters",
			input: "(run)",
			want:  program(call("run")),
		},
		{
			name:  "nested call",
			input: "(add 1 (subtract 4 2))",
			want: program(
				call("add", number("1"), call("subtract", number("4"), number("2"))),
			),
		},
		{
			name:  "multiple expressions",
			input: "(add 1 2) (run)",
			want: program(
				call("add", number("1"), number("2")),
				call("run"),
			),
		},
		{
			name:  "missing closing parenthesis",
			input: "(add 1 2",
			// Construct these tokens directly because the final number also exposes
			// a separate tokenizer end-of-input bounds issue.
			tokens: []Token{
				{Type: OPAREN, Literal: "("},
				{Type: NAME, Literal: "add"},
				{Type: NUM, Literal: "1"},
				{Type: NUM, Literal: "2"},
			},
			wantErr: true,
		},
		{
			name:    "missing function name",
			input:   "(1 2)",
			wantErr: true,
		},
		{
			name: "standalone name",
			// Construct this token directly so this test isolates parser behavior.
			// The current tokenizer has a separate end-of-input bounds issue for "add".
			tokens:  []Token{{Type: NAME, Literal: "add"}},
			wantErr: true,
		},
		{
			name:    "extra closing parenthesis",
			input:   "(add 1 2))",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := tt.tokens
			if tokens == nil {
				var err error
				tokens, err = tokenizer(tt.input)
				if err != nil {
					t.Fatalf("tokenizer(%q) returned an unexpected error: %v", tt.input, err)
				}
			}

			got, err := parse(tokens)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parse tokens for %q returned no error; want an error", tt.input)
				}
				return
			}

			if err != nil {
				t.Fatalf("parse tokens for %q returned an unexpected error: %v", tt.input, err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("parse tokens for %q\n got: %#v\nwant: %#v", tt.input, got, tt.want)
			}
		})
	}
}
