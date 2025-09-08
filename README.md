# 🔍 Sentinel AI

<!--![Repository Size](https://img.shields.io/github/repo-size/JawherKl/sentinel-ai)
![Last Commit](https://img.shields.io/github/last-commit/JawherKl/sentinel-ai)
![Forks](https://img.shields.io/github/forks/JawherKl/sentinel-ai)
![Stars](https://img.shields.io/github/stars/JawherKl/sentinel-ai)-->
[![Go Version](https://img.shields.io/badge/Go-1.24%2B-blue.svg)](https://golang.org/)
[![Gin Framework](https://img.shields.io/badge/Gin-Framework-green.svg)](https://gin-gonic.com/)
[![OpenRouter AI](https://img.shields.io/badge/OpenRouter-AI-black.svg)](https://openrouter.ai/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

<img width="520" alt="sentinel-ai" src="https://github.com/JawherKl/sentinel-ai/blob/main/sentinal-ai.png" />

### The AI-Powered Security Assistant for Developers

**Sentinel AI** is a cutting-edge development tool that integrates AI-powered security scanning directly into your workflow. It not only helps you write code but instantly reviews it for security vulnerabilities as you write, shifting security "left" to the moment of creation.

---

## ✨ Features

- **🔒 Real-time Security Scanning**: Detect vulnerabilities as you code with AST-based analysis
- **🤖 AI-Powered Explanations**: Get detailed explanations and fixes for security issues from multiple AI models
- **🔄 Multi-Model Support**: Choose from top AI models optimized for code analysis (DeepSeek, Grok, Qwen, GLM)
- **💬 Interactive Chat Interface**: Context-aware conversations with memory and session management
- **🔧 Code Refactoring**: AI-powered code improvement and optimization suggestions
- **📚 Documentation Generation**: Automatic code documentation creation
- **🚀 High Performance**: Built with Go for fast, efficient processing with caching and rate limiting
- **🎯 Extensible Architecture**: Easy to add new security rules, AI models, and language support

## 🏗️ Architecture Overview

| Component | Role | Value |
| :--- | :--- | :--- |
| **LLM Dev Assistant** | The "Assistant" Core - Provides code completion, refactoring, and documentation generation | Makes the tool desirable for everyday coding with AI-powered improvements |
| **API Security Scanner** | The "Security" Core - Advanced AST-based scanning with regex fallback for multiple vulnerability types | Delivers trusted security value with accurate detection and positioning |
| **Code Helper Chat** | The "Bridge" - Interactive sessions with context memory and follow-up support | Solves cryptic error messages and provides educational, context-aware explanations |

## 🛠️ Technical Stack

### Backend API (The Brain)
- **Language**: Go 1.21+ with Gin Web Framework
- **AI Integration**: OpenRouter API with multi-model support
- **Security Scanner**: Hybrid AST-based parsing + regex rules with line/column accuracy
- **Caching**: Intelligent explanation caching with configurable TTL
- **Rate Limiting**: Adaptive rate limiting for API protection
- **Error Handling**: Robust retry logic with exponential backoff

### Supported AI Models
- `deepseek` → `deepseek/deepseek-chat-v3.1` (Default - excellent for code)
- `grok` → `x-ai/grok-code-fast-1` (Fast and code-optimized)
- `qwen` → `qwen/qwen3-coder` (Specialized for programming)
- `glm` → `z-ai/glm-4.5-air` (General purpose with code support)

## 🚀 Quick Start

### Prerequisites
- Go 1.21 or later
- OpenRouter API account ([Sign up here](https://openrouter.ai/))

### Installation

1. **Clone the repository**
   ```bash
   git clone https://github.com/JawherKl/sentinel-ai.git
   cd sentinel-ai/backend
   ```

2. **Set up environment variables**
   ```bash
   export OPENROUTER_API_KEY='your-api-key-here'
   export OPENROUTER_MODEL='deepseek'  # Optional: deepseek, grok, qwen, glm
   export CACHE_TTL_HOURS='24'         # Cache duration in hours
   export RATE_LIMIT_RPM='60'          # Requests per minute limit
   ```

3. **Install dependencies and run**
   ```bash
   go mod download
   go run ./cmd/server
   ```

4. **Verify the server is running**
   ```bash
   curl http://localhost:8080/health?pretty=true
   ```

## 📡 API Usage Examples

### Security Analysis with Multiple Vulnerabilities
```bash
curl -X POST "http://localhost:8080/analyze?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "app.post(\"/user\", (req, res) => {\n  const userData = req.body;\n  db.query(\"INSERT INTO users VALUES (\" + userData.name + \")\");\n  res.send(\"<script>alert(\" + userData.name + \")</script>\");\n});",
    "language": "javascript",
    "file_path": "app.js",
    "model": "grok"
  }'
```

### Code Refactoring Suggestions
```bash
curl -X POST "http://localhost:8080/refactor?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "function processData(data) {\n  let result = [];\n  for (let i = 0; i < data.length; i++) {\n    if (data[i] > 10) {\n      result.push(data[i] * 2);\n    }\n  }\n  return result;\n}",
    "language": "javascript",
    "model": "deepseek"
  }'
```

### Documentation Generation
```bash
curl -X POST "http://localhost:8080/document?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "def calculate_statistics(data):\n    \"\"\"Calculate basic statistics for given data.\"\"\"\n    return {\n        \"mean\": sum(data) / len(data),\n        \"max\": max(data),\n        \"min\": min(data)\n    }",
    "language": "python",
    "model": "qwen"
  }'
```

### Interactive Chat Sessions
```bash
# Start a new chat session
curl -X POST "http://localhost:8080/chat/sessions?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "context": {
      "project": "web-app", 
      "language": "javascript",
      "focus": "security"
    }
  }'

# Send messages (replace SESSION_ID)
curl -X POST "http://localhost:8080/chat/sessions/SESSION_ID?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "message": "How can I prevent XSS in React applications?",
    "model": "deepseek"
  }'
```

## 🎯 Supported Vulnerabilities & Features

### Security Detection
- **🔐 Mass Assignment**: Direct `req.body` assignment without validation
- **💉 SQL Injection**: String concatenation in database queries
- **🌐 XSS Vulnerabilities**: InnerHTML assignment with user input
- **🔑 Hardcoded Secrets**: API keys, passwords, and tokens in code
- **📝 AST-Based Analysis**: Accurate Go code parsing with position tracking

### Developer Tools
- **🛠️ Code Refactoring**: AI-powered improvement suggestions
- **📚 Documentation**: Automatic function and API documentation
- **🚀 Performance Optimization**: Code optimization recommendations
- **💬 Interactive Chat**: Context-aware programming assistance
- **🔍 Multi-Language Support**: JavaScript, Python, Go, and more

## ⚙️ Configuration

### Environment Variables
| Variable | Description | Default |
| :--- | :--- | :--- |
| `OPENROUTER_API_KEY` | Your OpenRouter API key | **Required** |
| `OPENROUTER_MODEL` | Preferred AI model | `deepseek` |
| `CACHE_TTL_HOURS` | Explanation cache duration | `24` |
| `RATE_LIMIT_RPM` | API requests per minute limit | `60` |
| `SERVER_PORT` | HTTP server port | `8080` |

### Project Structure
```
sentinel-ai/backend/
├── cmd/
│   └── server/
│       └── main.go                 # Application entry point
├── internal/
│   ├── api/
│   │   └── openrouter/             # OpenRouter API client with rate limiting
│   ├── ai/
│   │   ├── client.go               # Main AI service
│   │   ├── assistant.go            # Refactoring & documentation features
│   │   ├── chat_manager.go         # Interactive chat sessions
│   │   └── cache.go                # Intelligent response caching
│   ├── scanner/
│   │   ├── scanner.go              # Main security scanner
│   │   └── ast_scanner.go          # AST-based analysis engine
│   ├── config/                     # Configuration management
│   ├── server/                     # HTTP server and routes
│   └── types/                      # Shared data structures
├── go.mod
├── go.sum
└── README.md
```

## 🔄 API Endpoints

| Endpoint | Method | Description | Example |
| :--- | :--- | :--- | :--- |
| `/health` | GET | Server status & AI connection | `curl http://localhost:8080/health` |
| `/models` | GET | Available AI models | `curl http://localhost:8080/models` |
| `/analyze` | POST | Security vulnerability analysis | [See example](#) |
| `/refactor` | POST | Code refactoring suggestions | [See example](#) |
| `/document` | POST | Documentation generation | [See example](#) |
| `/chat/sessions` | POST | Start new chat session | [See example](#) |
| `/chat/sessions/:id` | POST | Send chat message | [See example](#) |

## 🚀 Performance Features

- **⚡ Intelligent Caching**: Redundant API calls with 24-hour TTL
- **🛡️ Rate Limiting**: Configurable request rate limiting
- **🔄 Retry Logic**: Exponential backoff with jitter for failed requests
- **🎯 Error Handling**: Comprehensive error classification and recovery
- **📊 Session Management**: Efficient chat session with context memory

## 🔮 Roadmap

### ✅ Completed (Phase 4)
- [x] **Advanced AST-Based Scanning** - Hybrid parsing engine
- [x] **Multi-Model AI Support** - DeepSeek, Grok, Qwen, GLM integration
- [x] **Interactive Chat System** - Context-aware conversations with memory
- [x] **Code Refactoring Tools** - AI-powered improvement suggestions
- [x] **Documentation Generation** - Automatic code documentation
- [x] **Intelligent Caching** - Response caching with configurable TTL
- [x] **Rate Limiting** - API protection with adaptive limits
- [x] **Advanced Error Handling** - Robust retry and recovery system

### 🚧 Up Next (Phase 5)
- [ ] **VSCode Extension** - IDE integration with real-time scanning
- [ ] **CLI Tool** - Command-line interface for CI/CD pipelines
- [ ] **Custom Rules Engine** - User-defined security rules
- [ ] **Dashboard UI** - Web interface for team management
- [ ] **CI/CD Integration** - GitHub Actions, GitLab CI templates
- [ ] **Docker Container** - Production-ready packaging
- [ ] **Advanced Language Support** - TypeScript, Java, C# support

## 🤝 Contributing

We welcome contributions! Please feel free to:

1. **Fork** the repository
2. **Create** a feature branch: `git checkout -b feature/amazing-feature`
3. **Commit** your changes: `git commit -m 'Add amazing feature'`
4. **Push** to the branch: `git push origin feature/amazing-feature`
5. **Open** a Pull Request

### Development Setup
```bash
# Clone and setup
git clone https://github.com/JawherKl/sentinel-ai.git
cd sentinel-ai/backend

# Install dependencies
go mod download

# Set development environment
export OPENROUTER_API_KEY='your-test-key'
export OPENROUTER_MODEL='deepseek'

# Run with hot reload (install air first: go install github.com/air-verse/air@latest)
air
```

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [OpenRouter](https://openrouter.ai/) for providing access to multiple AI models
- [Gin Web Framework](https://gin-gonic.com/) for the excellent HTTP framework
- [DeepSeek](https://deepseek.com/), [Grok](https://x.ai/), [Qwen](https://qwen.com/), [GLM](https://glm.com/) for their AI models
- The Go community for amazing tools and libraries

## 📞 Support & Community

If you have any questions or need help:

1. Check the [Issues](https://github.com/JawherKl/sentinel-ai/issues) page
2. Create a new issue if your problem isn't already addressed
3. Join our discussions for community support
4. Star the repository if you find it useful! ⭐

---

**Sentinel AI** - Making secure coding accessible to every developer. 🚀

*Built with ❤️ using Go and OpenRouter AI*

---
<!--
<div align="center">
  
**⭐ Don't forget to star this repository if you find it helpful! ⭐**

[![Star History Chart](https://api.star-history.com/svg?repos=JawherKl/sentinel-ai&type=Date)](https://star-history.com/#JawherKl/sentinel-ai&Date)

</div>
-->
