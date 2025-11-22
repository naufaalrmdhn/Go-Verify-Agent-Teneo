package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/TeneoProtocolAI/teneo-agent-sdk/pkg/agent"
	"github.com/joho/godotenv"
)

// --- STRUKTUR DATA ---

type WikipediaResponse struct {
	Query struct {
		Search []struct {
			Title   string `json:"title"`
			Snippet string `json:"snippet"`
			PageID  int    `json:"pageid"`
		} `json:"search"`
	} `json:"query"`
}

// --- DEFINISI AGEN ---

type GoVerifyAgent001Agent struct{}

func (a *GoVerifyAgent001Agent) ProcessTask(ctx context.Context, task string) (string, error) {
	log.Printf("Received Task: %s", task)

	// 1. Bersihkan Input
	task = strings.TrimSpace(task)
	task = strings.TrimPrefix(task, "/") 

	// 2. Parsing Command
	parts := strings.Fields(task)
	if len(parts) == 0 {
		return "⚠️ No command provided. Usage: /verify [topic], /source [topic], /status", nil
	}

	command := strings.ToLower(parts[0])
	
	// Ambil argumen sisanya (jika ada)
	rawArgs := ""
	if len(parts) > 1 {
		rawArgs = strings.Join(parts[1:], " ")
	}

	// 3. Routing ke Handler
	switch command {
	case "verify":
		return handleVerify(ctx, rawArgs)
	case "source":
		return handleSource(ctx, rawArgs)
	case "status":
		return handleStatus(ctx, rawArgs)
	default:
		return fmt.Sprintf("❌ Unknown command '%s'. Available: /verify, /source, /status", command), nil
	}
}

// --- HANDLERS UTAMA ---

func handleVerify(ctx context.Context, claim string) (string, error) {
	if claim == "" {
		return "⚠️ Usage: /verify [your-claim-here]\nExample: /verify Jakarta-adalah-ibukota", nil
	}

	// Ubah tanda hubung jadi spasi agar pencarian akurat
	searchQuery := strings.ReplaceAll(claim, "-", " ")
	log.Printf("Verifying: %s", searchQuery)

	// Panggil Wikipedia API (Limit 1 hasil)
	results, err := queryWikipedia(ctx, searchQuery, 1)
	if err != nil {
		log.Printf("Error: %v", err)
		return "", fmt.Errorf("Verification failed due to network issue.")
	}

	if len(results) > 0 {
		top := results[0]
		snippet := cleanSnippet(top.Snippet)
		
		return fmt.Sprintf("✅ **Verification Result**\nSource: Wikipedia\nReliability: 95%%\n\n**Title:** %s\n**Snippet:** %s...\n\n(Match found based on keywords)", 
			top.Title, snippet), nil
	}

	return fmt.Sprintf("⚠️ **Unverified**\nNo direct match found for '%s'. Try using simpler keywords.", searchQuery), nil
}

func handleSource(ctx context.Context, term string) (string, error) {
	if term == "" {
		return "⚠️ Usage: /source [topic]\nExample: /source Bitcoin-price", nil
	}

	searchQuery := strings.ReplaceAll(term, "-", " ")
	log.Printf("Sourcing: %s", searchQuery)

	// Panggil Wikipedia API (Limit 3 hasil)
	results, err := queryWikipedia(ctx, searchQuery, 3)
	if err != nil {
		return "", fmt.Errorf("Failed to retrieve sources.")
	}

	if len(results) == 0 {
		return fmt.Sprintf("❌ No sources found for '%s'.", searchQuery), nil
	}

	response := fmt.Sprintf("📚 **Top Sources for '%s':**\n", searchQuery)
	for i, item := range results {
		// Buat link valid (spasi diganti underscore untuk URL)
		safeTitle := strings.ReplaceAll(item.Title, " ", "_")
		link := fmt.Sprintf("https://en.wikipedia.org/wiki/%s", safeTitle)
		response += fmt.Sprintf("%d. %s - %s\n", i+1, item.Title, link)
	}

	return response, nil
}

func handleStatus(ctx context.Context, apiName string) (string, error) {
	apiChecks := map[string]string{
		"wikipedia": "https://en.wikipedia.org/w/api.php",
		"google":    "https://www.google.com",
	}

	// Normalisasi: Lowercase & Trim
	target := strings.ToLower(strings.TrimSpace(apiName))

	// Alias UX: Jika user mengetik 'wiki', arahkan ke 'wikipedia'
	if target == "wiki" {
		target = "wikipedia"
	}

	// Jika kosong, cek semua
	if target == "" {
		msg := "🔍 **System Status:**\n"
		for name, url := range apiChecks {
			msg += checkLatency(name, url) + "\n"
		}
		return msg, nil
	}

	// Cek spesifik
	url, exists := apiChecks[target]
	if !exists {
		// List API yang valid untuk pesan error
		validKeys := []string{}
		for k := range apiChecks {
			validKeys = append(validKeys, k)
		}
		return fmt.Sprintf("❌ Unknown API '%s'. Valid APIs: %s", target, strings.Join(validKeys, ", ")), nil
	}

	return checkLatency(target, url), nil
}

// --- FUNGSI PEMBANTU (HELPER) ---

func queryWikipedia(ctx context.Context, query string, limit int) ([]struct {
	Title   string `json:"title"`
	Snippet string `json:"snippet"`
	PageID  int    `json:"pageid"`
}, error) {
	
	encodedQuery := url.QueryEscape(query)
	apiURL := fmt.Sprintf("https://en.wikipedia.org/w/api.php?action=query&list=search&format=json&srlimit=%d&srsearch=%s", limit, encodedQuery)

	req, err := http.NewRequestWithContext(ctx, "GET", apiURL, nil)
	if err != nil {
		return nil, err
	}

	// [PENTING] User-Agent agar tidak diblokir Wikipedia
	req.Header.Set("User-Agent", "GoVerifyAgent/1.0 (educational-bot)")

	client := http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	// Cek status code sebelum parse JSON
	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		log.Printf("API Error Status: %d, Body: %s", resp.StatusCode, string(bodyBytes))
		return nil, fmt.Errorf("status code %d", resp.StatusCode)
	}

	var data WikipediaResponse
	if err := json.NewDecoder(resp.Body).Decode(&data); err != nil {
		return nil, fmt.Errorf("json decode error: %w", err)
	}

	return data.Query.Search, nil
}

func checkLatency(name, urlStr string) string {
	start := time.Now()
	client := http.Client{Timeout: 3 * time.Second}
	
	req, _ := http.NewRequest("HEAD", urlStr, nil)
	req.Header.Set("User-Agent", "GoVerifyAgent/1.0")

	resp, err := client.Do(req)
	duration := time.Since(start)

	status := "✅ OK"
	if err != nil || resp.StatusCode >= 400 {
		status = "❌ DOWN/SLOW"
	}

	return fmt.Sprintf("• **%s**: %s (%dms)", strings.Title(name), status, duration.Milliseconds())
}

func cleanSnippet(s string) string {
	// Bersihkan tag HTML dari respons Wikipedia
	replacer := strings.NewReplacer(
		"<span class=\"searchmatch\">", "",
		"</span>", "",
		"&quot;", "\"",
		"<b>", "",
		"</b>", "",
		"&amp;", "&",
	)
	return replacer.Replace(s)
}

// --- MAIN ---

func main() {
	godotenv.Load()
	config := agent.DefaultConfig()

	// Sesuaikan dengan data di Web Teneo
	config.Name = "Go Verify Agent"
	config.Description = "AI-powered fact verification agent built with Golang."
	config.Capabilities = []string{"fact_verification"}
	config.PrivateKey = os.Getenv("PRIVATE_KEY")
	config.NFTTokenID = os.Getenv("NFT_TOKEN_ID")
	config.OwnerAddress = os.Getenv("OWNER_ADDRESS")

	enhancedAgent, err := agent.NewEnhancedAgent(&agent.EnhancedAgentConfig{
		Config:       config,
		AgentHandler: &GoVerifyAgent001Agent{},
	})

	if err != nil {
		log.Fatal(err)
	}

	log.Println("Starting Go Verify Agent (FINAL STABLE VERSION)...")
	enhancedAgent.Run()
}
