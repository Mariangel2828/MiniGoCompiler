# MiniGoCompiler

A compiler for Mini-GO, a subset of GoLang. Implemented in Go using ANTLR4 for the front-end and `llir/llvm` for LLVM code generation.

Course project for Compilers and Interpreters — Instituto Tecnológico de Costa Rica, San Carlos.

## Project structure

```
MiniGoCompiler/
├── MiniGo.g4                      # ANTLR4 grammar
├── go.mod                         # Go dependencies
├── Makefile                       # Build targets
├── test.mgo                       # Sample input file
│
├── cmd/minigoc/
│   └── main.go                    # Entry point (orchestrates the phases)
│
├── syntaxchecker/
│   ├── error_listener.go          # Captures lexical/syntactic errors
│   └── generated/                 # ANTLR4 auto-generated files
│
├── typechecker/
│   ├── type_checker.go            # Semantic analysis visitor
│   ├── symbol_table.go            # Symbol table with scopes
│   ├── symbols.go                 # Symbol types (Var, Func, Type, etc.)
│   ├── types.go                   # Type system
│   └── type_error.go              # Error sentinel to abort failing branches
│
├── encoder/
│   └── encoder.go                 # LLVM IR generator
│
├── editor/                        # Text editor (pending)
├── samples/                       # Sample programs
└── docs/                          # Final documentation
```

## Requirements

- **Go 1.22+** — https://go.dev/dl/
- **Java 11+** — only to run the ANTLR4 generator (`java -jar antlr...`)
- **clang or llc** — to compile the generated LLVM IR to an x86 executable. Usually shipped with LLVM:
  - macOS: `brew install llvm`
  - Linux: `sudo apt install llvm clang`
  - Windows: download LLVM from https://releases.llvm.org/

## Initial setup

```bash
# 1. Clone the repo
git clone <url>
cd MiniGoCompiler

# 2. Install Go dependencies
go mod tidy

# 3. Download the ANTLR4 jar and generate the lexer/parser
make generate

# 4. Build the binary
make build

# 5. Try it
make run
```

If `make generate` fails because Java is not found, install the JDK:
- macOS: `brew install openjdk`
- Linux: `sudo apt install default-jdk`
- Windows: https://adoptium.net/

## Compilation flow

```
test.mgo  →  Lexer  →  Parser  →  TypeChecker  →  Encoder  →  test.ll  →  clang  →  test.exe
            (ANTLR)    (ANTLR)     (semantic)     (LLVM IR)              (x86)
```

## Current project status

- [x] **Step 0:** Initial setup and grammar
- [ ] **Step 1:** Lexer + Error Listener
- [ ] **Step 2:** Parser + Error Listener
- [ ] **Step 3:** Type system
- [ ] **Step 4:** Symbol table
- [ ] **Step 5-8:** TypeChecker
- [ ] **Step 9-11:** LLVM Encoder
- [ ] **Step 12:** Text editor
- [ ] **Step 13:** Comprehensive tests

## Code conventions

- All code, comments, identifiers, and error messages are in **English**.
- Error messages use the prefixes: `SCANNER ERROR`, `PARSER ERROR`, `TYPE ERROR`.
- Every error reports line and column.
- Follow standard Go style (`gofmt`, `golint`).

## Relationship with the reference project (AlphaCompiler)

This project mirrors the architecture of the AlphaCompiler reference but ported to Go and extended with the features required by the Mini-GO specification.

| AlphaCompiler (Java) | MiniGoCompiler (Go) |
|---|---|
| `AlphaCompiler.g4` | `MiniGo.g4` |
| `pom.xml` | `go.mod` |
| `Main.java` | `cmd/minigoc/main.go` |
| `AlphaErrorListener.java` | `syntaxchecker/error_listener.go` |
| `AlphaCompilerTypeChecker.java` | `typechecker/type_checker.go` |
| `TablaSimbolos.java` | `typechecker/symbol_table.go` |
| `AlphaCompilerEncoder.java` | `encoder/encoder.go` |
