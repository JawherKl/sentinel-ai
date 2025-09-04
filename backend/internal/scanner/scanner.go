package scanner

import (
    "regexp"
	"sync"

    "github.com/JawherKl/backend/internal/types"
)

type Scanner struct {
    rules []Rule
	astScanner *ASTScanner
	mu         sync.Mutex
}

type Rule struct {
    ID          string
    Title       string
    Description string
    Severity    string
    Regex       *regexp.Regexp
	Language    string
}

func NewScanner() *Scanner {
	s := &Scanner{
		rules:      []Rule{},
		astScanner: NewASTScanner(),
	}
	s.loadRules()
	return s
}

// loadRules defines our initial set of security rules
func (s *Scanner) loadRules() {
	// Mass Assignment rule for JavaScript
	massAssignmentRule := Rule{
		ID:          "MASS_ASSIGNMENT_JS",
		Title:       "Potential Mass Assignment",
		Description: "Incoming request body is assigned directly to a variable without validation.",
		Severity:    "high",
		Regex:       regexp.MustCompile(`(const|let|var)\s+\w+\s*=\s*req\.body`),
		Language:    "javascript",
	}

	// SQL Injection patterns
	sqlInjectionRule := Rule{
		ID:          "SQL_INJECTION",
		Title:       "Potential SQL Injection",
		Description: "User input concatenated directly into SQL query without parameterization.",
		Severity:    "critical",
		Regex:       regexp.MustCompile(`\.(query|execute)\s*\(\s*["\'].*\+.*[\${\w\.]+.*\+.*["\']`),
		Language:    "",
	}

	// XSS patterns
	xssRule := Rule{
		ID:          "XSS",
		Title:       "Potential Cross-Site Scripting (XSS)",
		Description: "User input directly embedded in HTML response without sanitization.",
		Severity:    "high",
		Regex:       regexp.MustCompile(`\.(send|write|html)\s*\(\s*["\'].*\+.*[\${\w\.]+.*\+.*["\']`),
		Language:    "",
	}

	// Hardcoded secrets (basic pattern)
	hardcodedSecretRule := Rule{
		ID:          "HARDCODED_SECRET",
		Title:       "Potential Hardcoded Secret",
		Description: "Possible API key, password, or secret hardcoded in source.",
		Severity:    "medium",
		Regex:       regexp.MustCompile(`(api[_-]?key|password|secret|token)\s*[:=]\s*["'][^"']{10,}["']`),
		Language:    "",
	}

	s.rules = []Rule{massAssignmentRule, sqlInjectionRule, xssRule, hardcodedSecretRule}
}

// Scan runs all rules against the provided code and returns found vulnerabilities
func (s *Scanner) Scan(code, language string) []types.Vulnerability {
	s.mu.Lock()
	defer s.mu.Unlock()

    var vulnerabilities []types.Vulnerability

	// Use AST-based scanning first
	if astVulns, err := s.astScanner.ScanCode(code, language); err == nil {
		vulnerabilities = append(vulnerabilities, astVulns...)
	}
	
	// Fall back to regex rules for additional detection
    for _, rule := range s.rules {
		// Skip language-specific rules if they don't match
		if rule.Language != "" && rule.Language != language {
			continue
		}

        matches := rule.Regex.FindAllStringIndex(code, -1)
        for _, match := range matches {
			if len(match) >= 2 {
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
    }
	
    return vulnerabilities
}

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