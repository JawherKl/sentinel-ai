# 🔍 Sentinel AI

![Repository Size](https://img.shields.io/github/repo-size/JawherKl/sentinel-ai)
![Last Commit](https://img.shields.io/github/last-commit/JawherKl/sentinel-ai)
![Issues](https://img.shields.io/github/issues-raw/JawherKl/sentinel-ai)
![Forks](https://img.shields.io/github/forks/JawherKl/sentinel-ai)
![Stars](https://img.shields.io/github/stars/JawherKl/sentinel-ai)

<img width="520" alt="sentinel-ai" src="https://github.com/JawherKl/sentinel-ai/blob/main/sentinal-ai.png" />

### The AI-Powered Security Assistant for Developers

**Sentinel AI** is a cutting-edge development tool that integrates AI-powered security scanning directly into your workflow. It not only helps you write code but instantly reviews it for security vulnerabilities as you write, shifting security "left" to the moment of creation.

[![Go Version](https://img.shields.io/badge/Go-1.21%2B-blue.svg)](https://golang.org/)
[![Gin Framework](https://img.shields.io/badge/Gin-Framework-green.svg)](https://gin-gonic.com/)
[![OpenRouter AI](https://img.shields.io/badge/OpenRouter-AI-black.svg)](https://openrouter.ai/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

---

## ✨ Features

- **🔒 Real-time Security Scanning**: Detect vulnerabilities as you code
- **🤖 AI-Powered Explanations**: Get detailed explanations and fixes for security issues
- **🔄 Multi-Model Support**: Choose from top AI models optimized for code analysis
- **💬 Interactive Chat Interface**: Query the AI about security findings
- **🚀 High Performance**: Built with Go for fast, efficient processing
- **🔧 Extensible Architecture**: Easy to add new security rules and AI models

## 🏗️ Architecture Overview

| Component | Role | Value |
| :--- | :--- | :--- |
| **LLM Dev Assistant** | The "Assistant" Core - Provides code completion, refactoring, and documentation generation | Makes the tool desirable for everyday coding |
| **API Security Scanner** | The "Security" Core - Provides rules and scanning logic for APIs (REST/GraphQL) | Delivers trusted security value for engineering teams |
| **Code Helper Chat** | The "Bridge" - Allows users to interrogate and understand security findings | Solves cryptic error messages and educates developers |

## 🛠️ Technical Stack

### Backend API (The Brain)
- **Language**: Go 1.21+
- **Framework**: Gin Web Framework
- **AI Integration**: OpenRouter API
- **Security Scanner**: Custom regex-based rules with AST parsing support

### Supported AI Models
- `deepseek` → `deepseek/deepseek-chat-v3.1` (Default)
- `grok` → `x-ai/grok-code-fast-1`
- `qwen` → `qwen/qwen3-coder`
- `glm` → `z-ai/glm-4.5-air`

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

## 📡 API Usage

### Analyze Code for Security Vulnerabilities

```bash
curl -X POST "http://localhost:8080/analyze?pretty=true" \
  -H "Content-Type: application/json" \
  -d '{
    "code": "app.post(\"/user\", (req, res) => {\n  const userData = req.body;\n  db.users.save(userData);\n});",
    "language": "javascript",
    "file_path": "app.js",
    "model": "grok"
  }'
```

### Example Response
```json
{
    "vulnerabilities": [
        {
            "line": 2,
            "column": 8,
            "rule_id": "MASS_ASSIGNMENT_JS",
            "title": "Potential Mass Assignment",
            "description": "Incoming request body is assigned directly to a variable without validation.",
            "severity": "high"
        }
    ],
    "explanation": "This code demonstrates a mass assignment vulnerability...",
    "model_used": "grok"
}
```

### Available Endpoints

| Endpoint | Method | Description |
| :--- | :--- | :--- |
| `/health` | GET | Check server status and AI connection |
| `/models` | GET | List available AI models |
| `/analyze` | POST | Analyze code for security vulnerabilities |

## 🎯 Supported Vulnerabilities

Currently detects:
- **Mass Assignment** (Direct `req.body` assignment)
- **SQL Injection Patterns** (Basic detection)
- **XSS Vulnerabilities** (Inline script detection)
- **Hardcoded Secrets** (API keys, passwords)

*More vulnerabilities being added regularly!*

## ⚙️ Configuration

### Environment Variables

| Variable | Description | Default |
| :--- | :--- | :--- |
| `OPENROUTER_API_KEY` | Your OpenRouter API key | *Required* |
| `OPENROUTER_MODEL` | Preferred AI model | `deepseek` |
| `SERVER_PORT` | Server port | `8080` |

### Model Selection

Choose from these optimized AI models:

```bash
# Use Grok model
export OPENROUTER_MODEL='x-ai/grok-code-fast-1'

# Or specify per request
curl -X POST ... -d '{"model": "qwen", ...}'
```

## 🏗️ Project Structure

```
sentinel-ai/backend/
├── cmd/
│   └── server/
│       └── main.go          # Application entry point
├── internal/
│   ├── api/
│   │   └── openrouter/      # OpenRouter API client
│   ├── ai/                  # AI service layer
│   ├── config/              # Configuration management
│   ├── scanner/             # Security scanner engine
│   ├── server/              # HTTP server logic
│   └── types/               # Shared data structures
├── go.mod
└── README.md
```

## 🔮 Roadmap

- [ ] **VSCode Extension** - Integrate with IDE
- [ ] **CLI Tool** - Command-line interface
- [ ] **More Security Rules** - Expand vulnerability detection
- [ ] **AST-based Analysis** - More accurate parsing
- [ ] **Custom Rules Engine** - User-defined security rules
- [ ] **Dashboard** - Web interface for team management
- [ ] **CI/CD Integration** - GitHub Actions, GitLab CI

## 🤝 Contributing

We welcome contributions! Please feel free to:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## 📄 License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## 🙏 Acknowledgments

- [OpenRouter](https://openrouter.ai/) for providing access to multiple AI models
- [Gin Web Framework](https://gin-gonic.com/) for the excellent HTTP framework
- The Go community for amazing tools and libraries

## 📞 Support

If you have any questions or need help, please:

1. Check the [Issues](https://github.com/JawherKl/sentinel-ai/issues) page
2. Create a new issue if your problem isn't already addressed
3. Join our discussions for community support

---

**Sentinel AI** - Making secure coding accessible to every developer. 🚀

*Built with ❤️ using Go and OpenRouter AI*
```
