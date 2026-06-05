# =========================================================================
# Makefile for MiniGoCompiler
# =========================================================================
# Requirements:
#   - Go 1.22+
#   - Java 11+ (only to run the ANTLR4 generator)
#   - ANTLR4 jar (will be downloaded automatically by `make generate`)
#   - clang or llc (to compile the generated .ll to an x86 executable)
# =========================================================================

# Path to the ANTLR4 jar. If you don't have it, download from:
#   https://www.antlr.org/download/antlr-4.13.1-complete.jar
ANTLR_JAR ?= antlr-4.13.1-complete.jar
ANTLR_URL := https://www.antlr.org/download/antlr-4.13.1-complete.jar

# Directory where ANTLR generates the lexer/parser
GENERATED_DIR := syntaxchecker/generated

# The main binary
BIN := minigoc

# Default target: generate ANTLR sources and build the binary
.PHONY: all
all: generate build

# Downloads the ANTLR4 jar if missing
$(ANTLR_JAR):
	@echo ">> Downloading ANTLR4..."
	curl -L -o $(ANTLR_JAR) $(ANTLR_URL)

# Generates Go lexer/parser/visitor from MiniGo.g4
.PHONY: generate
generate: $(ANTLR_JAR)
	@echo ">> Generating lexer/parser with ANTLR4..."
	@mkdir -p $(GENERATED_DIR)
	java -jar $(ANTLR_JAR) \
		-Dlanguage=Go \
		-visitor \
		-no-listener \
		-package generated \
		-o $(GENERATED_DIR) \
		MiniGo.g4
	@echo ">> Done. Files placed in $(GENERATED_DIR)"

# Builds the binary
.PHONY: build
build:
	@echo ">> Building $(BIN)..."
	go build -o $(BIN) ./cmd/minigoc

# Runs the compiler on test.mgo
.PHONY: run
run: build
	./$(BIN) test.mgo

# Generates a .ll file from test.mgo and compiles it to an x86 executable
.PHONY: compile-sample
compile-sample: build
	./$(BIN) test.mgo > test.ll
	clang test.ll -o test.exe
	@echo ">> Executable created: ./test.exe"

# Unit tests
.PHONY: test
test:
	go test ./...

# Cleanup
.PHONY: clean
clean:
	rm -f $(BIN) test.ll test.exe
	rm -rf $(GENERATED_DIR)/*.go $(GENERATED_DIR)/*.interp $(GENERATED_DIR)/*.tokens

# Deep cleanup (includes the ANTLR jar)
.PHONY: distclean
distclean: clean
	rm -f $(ANTLR_JAR)

.PHONY: help
help:
	@echo "Available targets:"
	@echo "  make generate        - Generate lexer/parser with ANTLR4"
	@echo "  make build           - Build the minigoc binary"
	@echo "  make run             - Run minigoc on test.mgo"
	@echo "  make compile-sample  - Produce a .ll file and compile to x86 with clang"
	@echo "  make test            - Run unit tests"
	@echo "  make clean           - Remove generated files"
	@echo "  make distclean       - Deep clean (includes ANTLR jar)"
