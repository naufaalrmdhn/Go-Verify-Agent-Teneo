package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"
	"time" // Tambahkan untuk simulasi status dan timeout

	"github.com/TeneoProtocolAI/teneo-agent-sdk/pkg/agent"
	"github.com/joho/godotenv"
)

// Definisikan tipe struct untuk Agent
type GoVerifyAgent001Agent struct{}

func (a *GoVerifyAgent001Agent) ProcessTask(ctx context.Context, task string) (string, error) {
	// Task dari Teneo SDK sudah berupa string command, cth: "verify klaim saya adalah benar"

	log.Printf("Received task: %s", task)

	// Bersihkan task input
	task = strings.TrimSpace(task)
	// Kita berasumsi Teneo mengirim command tanpa awalan '/' di awal jika diparse dari Command field,
	// namun tetap bersihkan jika ada:
	task = strings.TrimPrefix(task, "/")

	// Pisahkan menjadi command dan argumen
	parts := strings.Fields(task)
	if len(parts) == 0 {
		return "No command provided. Available commands: /verify, /source, /status", nil
	}

	// Command adalah kata pertama (dikonversi ke lowercase untuk robustness)
	command := strings.ToLower(parts[0])
	// Argumen adalah sisa katanya
	args := parts[1:]

	// Route ke handler command yang sesuai
	switch command {
	case "verify":
		// Argumen multi-kata disatukan kembali untuk mengatasi bug multi-word Teneo
		claim := strings.Join(args, " ")
		return handleVerify(ctx, claim)

	case "source":
		// Argumen multi-kata disatukan kembali
		searchTerm := strings.Join(args, " ")
		return handleSource(ctx, searchTerm)

	case "status":
		// Argumen status bisa berupa satu kata (e.g., wikipedia) atau kosong
		apiName := ""
		if len(args) > 0 {
			apiName = strings.ToLower(args[0])
		}
		return handleStatus(ctx, apiName)

	default:
		return fmt.Sprintf("Unknown command '%s'. Available commands: /verify [claim], /source [term], /status [api]", command), nil
	}
}

// --- COMMAND HANDLERS ---

// handleVerify menangani perintah /verify
func handleVerify(ctx context.Context, claim string) (string, error) {
	if claim == "" {
		return "Please provide a claim to verify. Usage: /verify [your claim here]", nil
	}

	log.Printf("Verifying claim: \"%s\"", claim)

	// Implementasi CORE FUNCTIONALITY di sini:
	// 1. Buat goroutine untuk panggilan API ke Wikipedia/News API/dll.
	// 2. Gunakan channel untuk mengumpulkan hasil dari goroutine.
	// 3. Bandingkan hasil (cross-validation) dan berikan skor keandalan.

	// Placeholder Response
	return fmt.Sprintf("Processing claim: \"%s\". Querying multiple sources (Simulated result: 85%% Reliability).", claim), nil
}

// handleSource menangani perintah /source
func handleSource(ctx context.Context, searchTerm string) (string, error) {
	if searchTerm == "" {
		return "Please provide a search term. Usage: /source [term]", nil
	}

	log.Printf("Retrieving sources for: \"%s\"", searchTerm)

	// Implementasi:
	// 1. Panggil News API atau Knowledge API untuk mendapatkan daftar headline.
	// 2. Format menjadi daftar yang rapi.

	// Placeholder Response
	return fmt.Sprintf("Top 3 sources found for '%s':\n1. Source A - Link\n2. Source B - Link\n3. Source C - Link", searchTerm), nil
}

// handleStatus menangani perintah /status
func handleStatus(ctx context.Context, apiName string) (string, error) {
	// Implementasi:
	// 1. Panggil API diagnostik ringan ke dependensi eksternal.
	// 2. Catat waktu respons (latency).

	statusMsg := "Agent Internal Status: OK\n"
	
	// Simulasikan pengecekan API (akan diganti dengan panggilan HTTP HEAD yang sebenarnya)
	
	apiChecks := map[string]string{
		"wikipedia": "https://en.wikipedia.org/w/api.php", // Contoh API
		"news": 		"https://api.example.com/news", 	// Contoh API
	}
	
	for name, url := range apiChecks {
		if apiName == "" || apiName == name {
			// Simulasi Latency
			simulatedLatency := time.Duration(100+os.Getpid()%100) * time.Millisecond 
			
			statusMsg += fmt.Sprintf("API %s (%s): Status OK (Latency: %s)\n", name, url, simulatedLatency)
		}
	}
	
	if apiName != "" && apiChecks[apiName] == "" {
		statusMsg = fmt.Sprintf("Unknown API '%s'. Valid APIs: wikipedia, news", apiName)
	}

	return statusMsg, nil
}

// --- MAIN FUNCTION ---

func main() {
	// Memuat variabel lingkungan dari .env
	godotenv.Load()
	config := agent.DefaultConfig()

	// Metadata Agen Sesuai Form
	config.Name = "Go Verify Agent"
	config.Description = "AI-powered fact verification agent built with Golang. It concurrently queries multiple public sources (news, Wikipedia, knowledge bases) to cross-validate any claim, providing a reliability score and quick summary."
	config.Capabilities = []string{"fact_verification"}
	
	// Kunci dan ID dari environment variables
	config.PrivateKey = os.Getenv("PRIVATE_KEY")
	config.NFTTokenID = os.Getenv("NFT_TOKEN_ID")
	config.OwnerAddress = os.Getenv("OWNER_ADDRESS")

	enhancedAgent, err := agent.NewEnhancedAgent(&agent.EnhancedAgentConfig{
		Config: config,
		// Menghubungkan handler dengan Agent SDK
		AgentHandler: &GoVerifyAgent001Agent{},
	})

	if err != nil {
		log.Fatal("Failed to create agent: ", err)
	}

	log.Println("Starting Go Verify Agent...")
	enhancedAgent.Run()
}
