package tokenizer

import (
	"fmt"
	"os"
	"strings"
	"unicode"
	"unicode/utf8"

	"dupdetector/internal/filewalker"
)

type TokenType int

const (
	TokenKeyword TokenType = iota
	TokenIdentifier
	TokenString
	TokenNumber
	TokenOperator
	TokenPunctuation
	TokenComment
	TokenPlaceholder
)

type Token struct {
	Type     TokenType
	Value    string
	Line     int
	RawValue string
}

type FileTokens struct {
	Path    string
	Ext     string
	Tokens  []Token
	Lines   []string
	LineMap map[int]int
}

var GO_KEYWORDS = map[string]bool{
	"break": true, "case": true, "chan": true, "const": true, "continue": true,
	"default": true, "defer": true, "else": true, "fallthrough": true, "for": true,
	"func": true, "go": true, "goto": true, "if": true, "import": true,
	"interface": true, "map": true, "package": true, "range": true, "return": true,
	"select": true, "struct": true, "switch": true, "type": true, "var": true,
	"bool": true, "byte": true, "complex64": true, "complex128": true,
	"float32": true, "float64": true, "int": true, "int8": true, "int16": true,
	"int32": true, "int64": true, "rune": true, "string": true, "uint": true,
	"uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
	"true": true, "false": true, "nil": true, "iota": true, "len": true,
	"cap": true, "make": true, "new": true, "append": true, "copy": true,
	"delete": true, "panic": true, "recover": true, "close": true, "print": true,
	"println": true, "real": true, "imag": true, "complex": true,
	"error": true, "errors": true, "fmt": true, "os": true, "io": true,
}

var PYTHON_KEYWORDS = map[string]bool{
	"False": true, "None": true, "True": true, "and": true, "as": true,
	"assert": true, "async": true, "await": true, "break": true, "class": true,
	"continue": true, "def": true, "del": true, "elif": true, "else": true,
	"except": true, "finally": true, "for": true, "from": true, "global": true,
	"if": true, "import": true, "in": true, "is": true, "lambda": true,
	"nonlocal": true, "not": true, "or": true, "pass": true, "raise": true,
	"return": true, "try": true, "while": true, "with": true, "yield": true,
	"int": true, "float": true, "str": true, "bool": true, "list": true,
	"dict": true, "set": true, "tuple": true, "range": true, "len": true,
	"print": true, "type": true, "isinstance": true, "super": true, "self": true,
	"__init__": true, "__str__": true, "__repr__": true, "__len__": true,
	"abs": true, "all": true, "any": true, "bin": true, "chr": true,
	"dir": true, "divmod": true, "enumerate": true, "filter": true, "hex": true,
	"id": true, "input": true, "issubclass": true, "iter": true,
	"map": true, "max": true, "min": true,
	"next": true, "oct": true, "open": true, "ord": true, "pow": true,
	"reduce": true, "repr": true, "reversed": true, "round": true,
	"sorted": true, "sum": true, "zip": true,
}

var JS_KEYWORDS = map[string]bool{
	"break": true, "case": true, "catch": true, "class": true, "const": true,
	"continue": true, "debugger": true, "default": true, "delete": true, "do": true,
	"else": true, "export": true, "extends": true, "false": true, "finally": true,
	"for": true, "function": true, "if": true, "import": true, "in": true,
	"instanceof": true, "new": true, "null": true, "return": true, "super": true,
	"switch": true, "this": true, "throw": true, "true": true, "try": true,
	"typeof": true, "var": true, "void": true, "while": true, "with": true,
	"yield": true, "let": true, "async": true, "await": true, "static": true,
	"get": true, "set": true, "from": true, "as": true, "of": true,
	"Array": true, "Object": true, "String": true, "Number": true, "Boolean": true,
	"console": true, "log": true, "undefined": true, "NaN": true, "Infinity": true,
	"Math": true, "Date": true, "JSON": true, "Promise": true, "Map": true,
	"Set": true,
	"arguments": true, "Error": true, "Function": true, "RegExp": true,
	"parseInt": true, "parseFloat": true, "isNaN": true, "isFinite": true,
	"decodeURI": true, "encodeURI": true, "decodeURIComponent": true, "encodeURIComponent": true,
	"escape": true, "unescape": true, "eval": true,
}

var languageKeywords = map[string]map[string]bool{
	".go":  GO_KEYWORDS,
	".py":  PYTHON_KEYWORDS,
	".js":  JS_KEYWORDS,
	".jsx": JS_KEYWORDS,
	".ts":  JS_KEYWORDS,
	".tsx": JS_KEYWORDS,
}

var builtinFunctions = map[string]bool{
	"append": true, "cap": true, "close": true, "complex": true, "copy": true,
	"delete": true, "imag": true, "len": true, "make": true, "new": true,
	"panic": true, "print": true, "println": true, "real": true, "recover": true,
	"printf": true, "sprintf": true, "scanf": true, "sscanf": true,
	"open": true, "read": true, "write": true,
	"range": true, "enumerate": true, "zip": true, "map": true, "filter": true,
	"reduce": true, "sorted": true, "reversed": true, "min": true, "max": true,
	"sum": true, "abs": true, "round": true, "floor": true, "ceil": true,
	"push": true, "pop": true, "shift": true, "unshift": true, "slice": true,
	"splice": true, "concat": true, "join": true, "split": true, "indexOf": true,
	"lastIndexOf": true, "includes": true, "forEach": true,
	"find": true, "findIndex": true,
	"some": true, "every": true, "sort": true, "reverse": true,
}

func ProcessFiles(files []filewalker.FileInfo) ([]*FileTokens, error) {
	var result []*FileTokens

	for _, f := range files {
		ft, err := ProcessFile(f)
		if err != nil {
			return nil, fmt.Errorf("processing %s: %w", f.Path, err)
		}
		result = append(result, ft)
	}

	return result, nil
}

func ProcessFile(f filewalker.FileInfo) (*FileTokens, error) {
	content, err := os.ReadFile(f.Path)
	if err != nil {
		return nil, err
	}

	lines := strings.Split(string(content), "\n")
	tokens := tokenize(string(content), f.Ext)

	lineMap := make(map[int]int)
	currentLine := 1
	for i, tok := range tokens {
		lineMap[i] = tok.Line
		if tok.Line > currentLine {
			currentLine = tok.Line
		}
	}

	normalizedTokens := normalizeIdentifiers(tokens, f.Ext)

	return &FileTokens{
		Path:    f.Path,
		Ext:     f.Ext,
		Tokens:  normalizedTokens,
		Lines:   lines,
		LineMap: lineMap,
	}, nil
}

func tokenize(content string, ext string) []Token {
	var tokens []Token
	line := 1
	pos := 0
	runes := []rune(content)
	length := len(runes)

	keywords := languageKeywords[ext]
	if keywords == nil {
		keywords = make(map[string]bool)
	}

	for pos < length {
		r := runes[pos]

		if r == '\n' {
			line++
			pos++
			continue
		}

		if unicode.IsSpace(r) {
			pos++
			continue
		}

		if (ext == ".go" || ext == ".js" || ext == ".jsx" || ext == ".ts" || ext == ".tsx") &&
			r == '/' && pos+1 < length {
			if runes[pos+1] == '/' {
				commentStart := pos
				for pos < length && runes[pos] != '\n' {
					pos++
				}
				tokens = append(tokens, Token{
					Type:     TokenComment,
					Value:    "//",
					Line:     line,
					RawValue: string(runes[commentStart:pos]),
				})
				continue
			}
			if runes[pos+1] == '*' {
				commentStart := pos
				pos += 2
				for pos+1 < length && !(runes[pos] == '*' && runes[pos+1] == '/') {
					if runes[pos] == '\n' {
						line++
					}
					pos++
				}
				if pos+1 < length {
					pos += 2
				}
				tokens = append(tokens, Token{
					Type:     TokenComment,
					Value:    "/*",
					Line:     line,
					RawValue: string(runes[commentStart:pos]),
				})
				continue
			}
		}

		if ext == ".py" && r == '#' {
			commentStart := pos
			for pos < length && runes[pos] != '\n' {
				pos++
			}
			tokens = append(tokens, Token{
				Type:     TokenComment,
				Value:    "#",
				Line:     line,
				RawValue: string(runes[commentStart:pos]),
			})
			continue
		}

		if ext == ".py" && r == '"' && pos+2 < length && runes[pos+1] == '"' && runes[pos+2] == '"' {
			stringStart := pos
			pos += 3
			for pos+2 < length && !(runes[pos] == '"' && runes[pos+1] == '"' && runes[pos+2] == '"') {
				if runes[pos] == '\n' {
					line++
				}
				pos++
			}
			if pos+2 < length {
				pos += 3
			}
			tokens = append(tokens, Token{
				Type:     TokenString,
				Value:    "\"\"\"",
				Line:     line,
				RawValue: string(runes[stringStart:pos]),
			})
			continue
		}

		if ext == ".py" && r == '\'' && pos+2 < length && runes[pos+1] == '\'' && runes[pos+2] == '\'' {
			stringStart := pos
			pos += 3
			for pos+2 < length && !(runes[pos] == '\'' && runes[pos+1] == '\'' && runes[pos+2] == '\'') {
				if runes[pos] == '\n' {
					line++
				}
				pos++
			}
			if pos+2 < length {
				pos += 3
			}
			tokens = append(tokens, Token{
				Type:     TokenString,
				Value:    "'''",
				Line:     line,
				RawValue: string(runes[stringStart:pos]),
			})
			continue
		}

		if r == '"' || r == '\'' || (ext == ".go" && r == '`') {
			quote := r
			stringStart := pos
			pos++
			for pos < length && runes[pos] != quote {
				if runes[pos] == '\\' && pos+1 < length {
					pos += 2
					continue
				}
				if runes[pos] == '\n' {
					line++
				}
				pos++
			}
			if pos < length {
				pos++
			}
			tokens = append(tokens, Token{
				Type:     TokenString,
				Value:    "STR",
				Line:     line,
				RawValue: string(runes[stringStart:pos]),
			})
			continue
		}

		if unicode.IsDigit(r) || (r == '.' && pos+1 < length && unicode.IsDigit(runes[pos+1])) {
			numStart := pos
			hasDot := false
			for pos < length && (unicode.IsDigit(runes[pos]) || (!hasDot && runes[pos] == '.')) {
				if runes[pos] == '.' {
					hasDot = true
				}
				pos++
			}
			if pos < length && (runes[pos] == 'e' || runes[pos] == 'E') {
				pos++
				if pos < length && (runes[pos] == '+' || runes[pos] == '-') {
					pos++
				}
				for pos < length && unicode.IsDigit(runes[pos]) {
					pos++
				}
			}
			if ext == ".go" && pos < length && (runes[pos] == 'x' || runes[pos] == 'X') && numStart == pos-1 {
				pos++
				for pos < length && (unicode.IsDigit(runes[pos]) ||
					(runes[pos] >= 'a' && runes[pos] <= 'f') ||
					(runes[pos] >= 'A' && runes[pos] <= 'F')) {
					pos++
				}
			}
			tokens = append(tokens, Token{
				Type:     TokenNumber,
				Value:    "NUM",
				Line:     line,
				RawValue: string(runes[numStart:pos]),
			})
			continue
		}

		if unicode.IsLetter(r) || r == '_' {
			idStart := pos
			for pos < length && (unicode.IsLetter(runes[pos]) || unicode.IsDigit(runes[pos]) || runes[pos] == '_') {
				pos++
			}
			value := string(runes[idStart:pos])
			tokType := TokenIdentifier
			if keywords[value] || builtinFunctions[value] {
				tokType = TokenKeyword
			}
			tokens = append(tokens, Token{
				Type:     tokType,
				Value:    value,
				Line:     line,
				RawValue: value,
			})
			continue
		}

		if isOperatorRune(r) {
			opStart := pos
			pos++
			for pos < length && isOperatorRune(runes[pos]) {
				pos++
			}
			value := string(runes[opStart:pos])
			tokens = append(tokens, Token{
				Type:     TokenOperator,
				Value:    value,
				Line:     line,
				RawValue: value,
			})
			continue
		}

		if isPunctuationRune(r) {
			tokens = append(tokens, Token{
				Type:     TokenPunctuation,
				Value:    string(r),
				Line:     line,
				RawValue: string(r),
			})
			pos++
			continue
		}

		pos++
	}

	return tokens
}

func isOperatorRune(r rune) bool {
	return r == '+' || r == '-' || r == '*' || r == '/' || r == '%' ||
		r == '=' || r == '!' || r == '<' || r == '>' || r == '&' ||
		r == '|' || r == '^' || r == '~' || r == '?' || r == ':'
}

func isPunctuationRune(r rune) bool {
	return r == '(' || r == ')' || r == '[' || r == ']' || r == '{' || r == '}' ||
		r == ',' || r == ';' || r == '.' || r == '@' || r == '$'
}

func getKeywordsForExt(ext string) map[string]bool {
	switch ext {
	case ".go":
		return GO_KEYWORDS
	case ".py":
		return PYTHON_KEYWORDS
	case ".js", ".jsx", ".ts", ".tsx":
		return JS_KEYWORDS
	default:
		return languageKeywords[ext]
	}
}

func isKeyword(value string, ext string) bool {
	keywords := getKeywordsForExt(ext)
	if keywords != nil && keywords[value] {
		return true
	}
	if builtinFunctions[value] {
		return true
	}
	return false
}

func normalizeIdentifiers(tokens []Token, ext string) []Token {
	normalized := make([]Token, len(tokens))
	varMap := make(map[string]string)
	varCount := 0
	funcMap := make(map[string]string)
	funcCount := 0
	keywords := getKeywordsForExt(ext)

	for i, tok := range tokens {
		normalized[i] = tok

		if tok.Type == TokenIdentifier {
			if keywords != nil && keywords[tok.Value] {
				continue
			}
			if builtinFunctions[tok.Value] {
				continue
			}

			if isFunctionContext(tokens, i, ext) {
				if _, exists := funcMap[tok.Value]; !exists {
					funcMap[tok.Value] = fmt.Sprintf("FUNC%d", funcCount)
					funcCount++
				}
				normalized[i].Value = funcMap[tok.Value]
			} else {
				if _, exists := varMap[tok.Value]; !exists {
					varMap[tok.Value] = fmt.Sprintf("VAR%d", varCount)
					varCount++
				}
				normalized[i].Value = varMap[tok.Value]
			}
			normalized[i].Type = TokenPlaceholder
		}
	}

	return normalized
}

func isFunctionContext(tokens []Token, idx int, ext string) bool {
	if idx+1 < len(tokens) && tokens[idx+1].Value == "(" {
		return true
	}

	if idx > 0 {
		prevTok := tokens[idx-1]
		if prevTok.Value == "func" || prevTok.Value == "def" ||
			prevTok.Value == "function" || prevTok.Value == "class" ||
			prevTok.Value == "type" {
			return true
		}
	}

	if ext == ".go" && idx > 1 {
		if tokens[idx-1].Value == "." && tokens[idx-2].Type == TokenPlaceholder {
			return true
		}
	}

	return false
}

func CountTokensPerLine(tokens []Token) map[int]int {
	lineCount := make(map[int]int)
	for _, tok := range tokens {
		lineCount[tok.Line]++
	}
	return lineCount
}

func GetLineForTokenIndex(tokens []Token, idx int) int {
	if idx < 0 || idx >= len(tokens) {
		return 0
	}
	return tokens[idx].Line
}

func Utf8Len(s string) int {
	return utf8.RuneCountInString(s)
}
