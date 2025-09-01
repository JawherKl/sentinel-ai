# Sentinel AI 
### The AI-Powered Security Assistant for Developers.

## **Core Concept:** 
A VSCode extension that uses AI to not only help you write code but to **instantly review it for security vulnerabilities** as you write it, directly in your IDE. It shifts security "left" all the way to the moment of creation.

---

## Architecture & How The Ideas Merge


| Feature | Role in "Sentinel AI" | Value Add |
| :--- | :--- | :--- |
| **LLM Dev Assistant** | **The "Assistant" Core.** Provides the code completion, refactoring, and doc generation. This is the user-friendly, productive face of the extension. | Makes the tool desirable and useful for everyday coding, ensuring developers *want* to use it. |
| **API Security Scanner** | **The "Security" Core.** Provides the rules, checks, and scanning logic for APIs (REST/GraphQL). This is the rigorous, rule-based engine. | Provides the deep, trusted security value that makes the tool essential for engineering teams. |
| **Code Helper Chat** | **The "Bridge".** The chat interface becomes the way users **interrogate and understand** the security findings. It explains the "what" and "why" behind vulnerabilities. | Solves the biggest problem with traditional linters: cryptic error messages. It educates the developer. |

---

## Technical Stack & Implementation Plan

**1. The VSCode Extension (The Client)**
*   **Language:** TypeScript
*   **Framework:** VSCode Extension API
*   **Responsibilities:**
    *   Provide the UI (chat panel, hover tips, inline warnings).
    *   Analyze the active text document for patterns.
    *   Communicate with the backend service via API calls.

**2. The Backend API (The Brain)**
*   **Language:** Go (great for CLI tools; a strong choice if you want to focus on the security scanner part).
*   **Framework:** Gin (Go).
*   **Responsibilities:**
    *   **Security Scanner Engine:** Run static analysis rules (e.g., using regex patterns, AST parsing) to find.
    *   **AI Integration Layer:**
        *   Receive code snippets from the extension.
        *   **Orchestrate AI Calls:** Decide whether to call the AI for a fix, an explanation, or a completion.
        *   **Prompt Engineering:** Craft sophisticated prompts for the LLM like: *"The following code has a [VULNERABILITY_NAME] vulnerability. Explain it to a developer in simple terms and provide a secure code fix in [LANGUAGE]."*
    *   **Manage API Keys:** Securely handle keys for OpenAI/Anthropic.

**3. The AI Services**
*   **OpenAI GPT-4 API** or **Anthropic Claude API**: For all natural language understanding, explanation, and code generation tasks.

**4. DevOps & Packaging**
*   **CI/CD:** GitHub Actions to automatically test and release new versions of the VSCode extension.
*   **Packaging:** The backend can be distributed as a Docker container.
*   **Configuration:** Allow users to point the extension to their own self-hosted backend..

---

### Why This Project

1.  **Solves a Real Business Problem:** Security breaches are costly. You're building a tool that directly prevents them and saves companies money.
2.  **Demonstrates Elite-Level Synthesis:** You're not just using an API; you're connecting **IDE tooling, AI reasoning, security expertise, and DevOps practices** into a single, seamless product.
3.  **Showcases "Platform Thinking":** It's not a one-trick pony. It's an extensible platform. You could later add rules for other vulnerabilities, support more languages, etc.
