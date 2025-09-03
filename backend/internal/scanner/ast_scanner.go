package scanner

import (
	"go/ast"
	"go/parser"
	"go/token"
	"regexp"
	"strings"

	"github.com/JawherKl/backend/internal/types"
)

type ASTScanner struct {
	fset *token.FileSet
}

func NewASTScanner() *ASTScanner {
	return &ASTScanner{
		fset: token.NewFileSet(),
	}
}

// AST patterns for different languages
var astPatterns = map[string][]struct {
	pattern   string
	ruleID    string
	title     string
	desc      string
	severity  string
}{
	"javascript": {
		{
			pattern:  `\b(?:query|execute)\s*\(\s*[^)]*\$\{?[^}]*\}?[^)]*\)`,
			ruleID:   "JS_SQL_INJECTION",
			title:    "JavaScript SQL Injection",
			desc:     "Template literals or concatenation in database queries",
			severity: "critical",
		},
		{
			pattern:  `\.innerHTML\s*=\s*[^;]*\+[^;]*`,
			ruleID:   "JS_XSS",
			title:    "JavaScript XSS Vulnerability",
			desc:     "Direct innerHTML assignment with user input",
			severity: "high",
		},
	},
	"go": {
		{
			pattern:  `fmt\.Sprintf\(".*%s.*",.*\)`,
			ruleID:   "GO_SQL_INJECTION", 
			title:    "Go SQL Injection",
			desc:     "String formatting in SQL queries",
			severity: "critical",
		},
	},
}

func (a *ASTScanner) ScanCode(code, language string) ([]types.Vulnerability, error) {
	var vulnerabilities []types.Vulnerability

	// Use regex patterns for the language
	if patterns, exists := astPatterns[language]; exists {
		for _, pattern := range patterns {
			regex := regexp.MustCompile(pattern.pattern)
			matches := regex.FindAllStringIndex(code, -1)
			
			for _, match := range matches {
				line, column := getLineAndColumn(code, match[0])
				vuln := types.Vulnerability{
					Line:        line,
					Column:      column,
					RuleID:      pattern.ruleID,
					Title:       pattern.title,
					Description: pattern.desc,
					Severity:    pattern.severity,
				}
				vulnerabilities = append(vulnerabilities, vuln)
			}
		}
	}

	// Add Go AST parsing for Go code
	if language == "go" {
		goVulns, err := a.scanGoAST(code)
		if err == nil { // Ignore AST errors, fall back to regex
			vulnerabilities = append(vulnerabilities, goVulns...)
		}
	}

	return vulnerabilities, nil
}

func (a *ASTScanner) scanGoAST(code string) ([]types.Vulnerability, error) {
	file, err := parser.ParseFile(a.fset, "", code, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var vulnerabilities []types.Vulnerability

	ast.Inspect(file, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.CallExpr:
			if fun, ok := x.Fun.(*ast.SelectorExpr); ok {
				// Detect SQL query functions
				if selName := fun.Sel.Name; strings.Contains(selName, "Query") {
					if len(x.Args) > 0 {
						if basicLit, ok := x.Args[0].(*ast.BasicLit); ok && basicLit.Kind == token.STRING {
							// Check for string formatting in SQL
							if strings.Contains(basicLit.Value, "%s") || strings.Contains(basicLit.Value, "+") {
								vuln := types.Vulnerability{
									Line:        a.fset.Position(x.Pos()).Line,
									Column:      a.fset.Position(x.Pos()).Column,
									RuleID:      "GO_AST_SQL_INJECTION",
									Title:       "Go AST-Detected SQL Injection",
									Description: "String formatting or concatenation in SQL query",
									Severity:    "critical",
								}
								vulnerabilities = append(vulnerabilities, vuln)
							}
						}
					}
				}
			}
		}
		return true
	})

	return vulnerabilities, nil
}