#!/bin/bash

# Sentinel AI API Test Script
echo "🚀 Starting Sentinel AI API Tests..."
echo "=========================================="

# Wait for server to be ready
sleep 2

# Test 1: Health Check
echo "=== 1. Testing Health Endpoint ==="
curl -s "http://localhost:8080/health?pretty=true"
echo -e "\n"

# Test 2: Models
echo "=== 2. Testing Models Endpoint ==="
curl -s "http://localhost:8080/models?pretty=true"
echo -e "\n"

# Test 3: Basic Analysis
echo "=== 3. Testing Security Analysis (Basic) ==="
curl -X POST "http://localhost:8080/analyze?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "const userData = req.body;",
    "language": "javascript",
    "file_path": "app.js"
  }'
echo -e "\n"

# Test 4: Advanced Analysis
echo "=== 4. Testing Security Analysis (Multiple Vulns) ==="
curl -X POST "http://localhost:8080/analyze?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "app.post(\"/user\", (req, res) => {\n  const userData = req.body;\n  db.query(\"INSERT INTO users VALUES (\" + userData.name + \")\");\n  res.send(\"<script>alert(\" + userData.name + \")</script>\");\n});",
    "language": "javascript",
    "file_path": "app.js",
    "model": "grok"
  }'
echo -e "\n"

# Test 5: Refactoring
echo "=== 5. Testing Refactoring Endpoint ==="
curl -X POST "http://localhost:8080/refactor?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "function calculate(a,b) { return a + b; }",
    "language": "javascript",
    "model": "deepseek"
  }'
echo -e "\n"

# Test 6: Documentation
echo "=== 6. Testing Documentation Endpoint ==="
curl -X POST "http://localhost:8080/document?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "function calculate(a, b) { return a + b; }",
    "language": "javascript",
    "model": "qwen"
  }'
echo -e "\n"

# Test 7: Chat Session
echo "=== 7. Starting New Chat Session ==="
SESSION_RESPONSE=$(curl -s -X POST "http://localhost:8080/chat/sessions?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "context": {
      "project": "security-scanner", 
      "language": "javascript"
    }
  }')
echo "$SESSION_RESPONSE"
echo -e "\n"

# Extract session ID from response
SESSION_ID=$(echo "$SESSION_RESPONSE" | grep -o '"session_id":"[^"]*"' | cut -d'"' -f4)
if [ -n "$SESSION_ID" ]; then
    echo "=== 8. Sending Chat Message (Session: $SESSION_ID) ==="
    curl -X POST "http://localhost:8080/chat/sessions/$SESSION_ID?pretty=true" \
      -H "Content-Type: application/json" \
      -d '{
        "message": "How can I prevent SQL injection in Node.js?",
        "model": "deepseek"
      }'
    echo -e "\n"
else
    echo "⚠️  Could not extract session ID"
fi

echo "✅ All tests completed!"