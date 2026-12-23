# Small Compiler

An educational source-to-source compiler written in Go. It translates a small Lisp-like function-call syntax into C-like function calls.

```text
(add 2 (subtract 4 1))
```

becomes:

```text
add(2, subtract(4, 1));
```

## Compiler pipeline

The compiler is organized into four main stages:

1. **Tokenizer** — converts source text into tokens.
2. **Parser** — builds a source abstract syntax tree (AST).
3. **Transformer** — converts the source AST into a target AST.
4. **Code generator** — emits C-like source text from the target AST.

The project also includes a reusable depth-first AST traverser with visitor callbacks.

## Supported language

The source language supports:

- Non-negative whole numbers
- Alphabetic function names
- Function calls with zero or more arguments
- Nested function calls
- Multiple top-level calls

Examples:

```text
(run)
(add 1 2)
(add 2 (subtract 4 1))
```

## Run the tests

With Go installed, run:

```sh
go test compiler.go compiler_test.go
```

The tests cover tokenization, parsing, AST traversal, transformation, code generation, complete compilation, and malformed input.

## Scope

This project demonstrates a compiler pipeline. It translates source code but does not execute the generated calls or calculate their results.
