package scanner

import (
    "regexp"
    "github.com/JawherKl/backend/internal/types"
)

type Scanner struct {
    rules []Rule
}

type Rule struct {
    ID          string
    Title       string
    Description string
    Severity    string
    Regex       *regexp.Regexp
    // We would add AST-based matching logic here later
}

func NewScanner() *Scanner {
    s := &Scanner{}
    s.loadRules()
    return s
}

// loadRules defines our initial set of security rules
func (s *Scanner) loadRules() {
    // Rule for detecting direct `req.body` assignment in JavaScript/TypeScript
    massAssignmentRule := Rule{
        ID:          "MASS_ASSIGNMENT_JS",
        Title:       "Potential Mass Assignment",
        Description: "Incoming request body is assigned directly to a variable without validation.",
        Severity:    "high",
        Regex:       regexp.MustCompile(`(const|let|var)\s+\w+\s*=\s*req\.body`),
    }
    s.rules = []Rule{massAssignmentRule}
}

// Scan runs all rules against the provided code and returns found vulnerabilities
func (s *Scanner) Scan(code, language string) []types.Vulnerability {
    var vulnerabilities []types.Vulnerability

    for _, rule := range s.rules {
        matches := rule.Regex.FindAllStringIndex(code, -1)
        for _, match := range matches {
            // Calculate line and column (simplified)
            line, column := getLineAndColumn(code, match[0])
            vuln := types.Vulnerability{
                Line:        line,
                Column:      column,
                RuleID:      rule.ID,
                Title:       rule.Title,
                Description: rule.Description,
                Severity:    rule.Severity,
            }
            vulnerabilities = append(vulnerabilities, vuln)
        }
    }
    return vulnerabilities
}

// getLineAndColumn is a helper to find line/column from a string index
// This is a simplified version. For a real tool, you'd need a more robust method.
func getLineAndColumn(code string, index int) (line, column int) {
    line = 1
    column = 1
    for i, ch := range code {
        if i == index {
            return
        }
        if ch == '\n' {
            line++
            column = 1
        } else {
            column++
        }
    }
    return
}