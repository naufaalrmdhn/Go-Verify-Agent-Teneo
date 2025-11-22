# Go Verify Agent 🛡️

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![Platform](https://img.shields.io/badge/Platform-Teneo_Protocol-blue)
![License](https://img.shields.io/badge/License-MIT-green)

## 📖 1. What is Go Verify Agent?
**Go Verify Agent** is a lightweight, high-performance intelligent agent built on the **Teneo Protocol** using **Golang**. Unlike simple static bots, this agent acts as a real-time bridge between the Teneo Chat interface and the vast knowledge base of **Wikipedia**.

It is designed to be a **Fact-Checker** and **System Monitor**, allowing users to verify claims, retrieve credible sources, and check network latency without leaving the chat room.

## 💡 2. Why did we build it? (The Philosophy)
In the context of the Teneo Agent Competition, we focused on three core pillars: **Innovation, Stability, and Utility**.

* **Why Golang?**
    We chose Go over Python or Node.js to demonstrate **Stability** and **Performance**. Go's concurrency model (Goroutines) allows the agent to handle network requests (like checking API latency in `/status`) extremely efficiently, even on small VPS instances.
* **Why Wikipedia API?**
    To ensure **Real Adoption**, an agent must provide accurate, non-hallucinated data. Wikipedia offers a massive, constantly updated dataset that provides real value to users compared to static responses.
* **Why the "Hyphen-Input" Logic?**
    We encountered a constraint in the current Teneo UI regarding multi-word arguments. Instead of waiting for a fix, we **Innovated** a solution: sanitizing hyphenated inputs (e.g., `Elon-Musk`) into natural language queries automatically.

## ⚙️ 3. How does it work? (Technical Architecture)

The agent operates on a robust pipeline:

1.  **Input Parsing:** The agent receives a command (e.g., `/verify Jakarta-is-capital`). It parses the string and sanitizes the input by replacing hyphens (`-`) with spaces (` `).
2.  **Anti-Blocking Mechanism:** It constructs an HTTP request with a custom `User-Agent` header to emulate a legitimate browser, preventing the Wikipedia API from blocking the request.
3.  **Data Fetching & Parsing:**
    * It sends the request to `en.wikipedia.org/w/api.php`.
    * It validates the HTTP Status Code (handling 403/500 errors gracefully).
    * It decodes the JSON response into strict Golang Structs.
4.  **Response Formatting:** The agent strips HTML tags from the data and formats it into a clean Markdown response for the user.

## 🚀 Features & Commands

### 🔍 `/verify [claim]`
Verifies a factual statement.
* **Input:** `/verify Earth-is-round`
* **Process:** Searches for the exact phrase/keywords in Wikipedia summaries.
* **Output:** Reliability score, title, and a snippet of the article.

### 📚 `/source [topic]`
Retrieves clickable references.
* **Input:** `/source Golang-concurrency`
* **Process:** Fetches top 3 related articles.
* **Output:** A list of valid, clickable URLs (`https://en.wikipedia.org/wiki/...`).

### ⚡ `/status [optional: api_name]`
Checks system health and network latency.
* **Input:** `/status` or `/status google`
* **Process:** Performs a real-time `HTTP HEAD` request to external servers.
* **Output:** Status (OK/DOWN) and Latency in milliseconds (e.g., `15ms`).

## 🛠️ Installation

1.  **Clone Repo:** `git clone https://github.com/yourusername/go-verify-agent.git`
2.  **Setup Env:** Create `.env` with `PRIVATE_KEY`, `NFT_TOKEN_ID`, `OWNER_ADDRESS`.
3.  **Run:** `go run main.go`

---
*Built with ❤️ for the Teneo Community.*
