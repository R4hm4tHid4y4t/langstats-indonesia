package main

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"
)

// ──────────────────────────────────────────
//  ANSI Color Codes
// ──────────────────────────────────────────

const (
	Reset  = "\033[0m"
	Bold   = "\033[1m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Magenta = "\033[35m"
	Cyan   = "\033[36m"
	White  = "\033[37m"
)

// ──────────────────────────────────────────
//  Data Model
// ──────────────────────────────────────────

// Language holds all metadata about a programming language.
type Language struct {
	Name        string   `json:"name"`
	Paradigm    string   `json:"paradigm"`
	Compilation string   `json:"compilation"`
	Performance string   `json:"performance"`
	Concurrency string   `json:"concurrency"`
	ErrorModel  string   `json:"error_model"`
	UseCases    []string `json:"use_cases"`
	Companies   []string `json:"notable_companies_indonesia"`
	PopRank     int      `json:"popularity_rank_indonesia_2024"`
	LearnScore  int      `json:"ease_of_learning_score"` // 1-10
	SpeedScore  int      `json:"speed_score"`            // 1-10
	EcoScore    int      `json:"ecosystem_score"`        // 1-10
}

// BenchResult holds result from the goroutine benchmark.
type BenchResult struct {
	WorkerID  int
	TasksDone int
	Duration  time.Duration
	Language  string
}

var languages = []Language{
	{
		Name:        "Golang",
		Paradigm:    "Procedural + minimal OOP",
		Compilation: "Native binary",
		Performance: "Very Fast",
		Concurrency: "Goroutines + Channels",
		ErrorModel:  "Explicit error return values",
		UseCases:    []string{"High-performance backend API", "Microservices", "Cloud-native apps", "DevOps tools (Docker, K8s)"},
		Companies:   []string{"Gojek", "Tokopedia", "Grab", "Halodoc", "Kumparan", "Ruangguru"},
		PopRank:     1,
		LearnScore:  8,
		SpeedScore:  10,
		EcoScore:    8,
	},
	{
		Name:        "Python",
		Paradigm:    "Multi-paradigm",
		Compilation: "Interpreted",
		Performance: "Moderate",
		Concurrency: "Threads / AsyncIO",
		ErrorModel:  "Try-Except exceptions",
		UseCases:    []string{"Data Science & AI/ML", "Scripting & automation", "Web (Django, Flask)", "Research"},
		Companies:   []string{"Traveloka", "Bukalapak", "Dana", "Tiket.com"},
		PopRank:     2,
		LearnScore:  10,
		SpeedScore:  5,
		EcoScore:    10,
	},
	{
		Name:        "Java",
		Paradigm:    "Classical OOP",
		Compilation: "JVM (bytecode)",
		Performance: "High",
		Concurrency: "Threads + Executor",
		ErrorModel:  "Try-Catch exceptions",
		UseCases:    []string{"Enterprise applications", "Android development", "Banking systems", "Large-scale backend"},
		Companies:   []string{"Bank BRI", "Mandiri", "BCA Tech", "Shopee Indonesia"},
		PopRank:     3,
		LearnScore:  6,
		SpeedScore:  8,
		EcoScore:    9,
	},
}

// ──────────────────────────────────────────
//  Helpers
// ──────────────────────────────────────────

func printBanner() {
	banner := `
  ██╗      █████╗ ███╗   ██╗ ██████╗ ███████╗████████╗ █████╗ ████████╗███████╗
  ██║     ██╔══██╗████╗  ██║██╔════╝ ██╔════╝╚══██╔══╝██╔══██╗╚══██╔══╝██╔════╝
  ██║     ███████║██╔██╗ ██║██║  ███╗███████╗   ██║   ███████║   ██║   ███████╗ 
  ██║     ██╔══██║██║╚██╗██║██║   ██║╚════██║   ██║   ██╔══██║   ██║   ╚════██║ 
  ███████╗██║  ██║██║ ╚████║╚██████╔╝███████║   ██║   ██║  ██║   ██║   ███████║ 
  ╚══════╝╚═╝  ╚═╝╚═╝  ╚═══╝ ╚═════╝ ╚══════╝   ╚═╝   ╚═╝  ╚═╝   ╚═╝   ╚══════╝ 
`
	fmt.Println(Cyan + banner + Reset)
	fmt.Println(Bold + "  🇮🇩  Popular Programming Languages in Indonesia – Powered by Go" + Reset)
	fmt.Println(strings.Repeat("─", 72))
}

func bar(score, max int, color string) string {
	filled := score * 20 / max
	return color + strings.Repeat("█", filled) + Reset + strings.Repeat("░", 20-filled) +
		fmt.Sprintf(" %d/%d", score, max)
}

func colorForLang(name string) string {
	switch name {
	case "Golang":
		return Cyan
	case "Python":
		return Yellow
	case "Java":
		return Red
	}
	return White
}

// ──────────────────────────────────────────
//  Mode 1 – Language Stats
// ──────────────────────────────────────────

func showStats() {
	printBanner()
	fmt.Printf("\n%s📊  LANGUAGE COMPARISON TABLE (Indonesia, 2024)%s\n\n", Bold+Green, Reset)

	for _, lang := range languages {
		col := colorForLang(lang.Name)
		fmt.Printf("%s┌─────────────────────────────────────────────────────┐%s\n", col, Reset)
		fmt.Printf("%s│  #%d  %-48s│%s\n", col+Bold, lang.PopRank, lang.Name, Reset)
		fmt.Printf("%s└─────────────────────────────────────────────────────┘%s\n", col, Reset)

		fmt.Printf("  %-18s %s\n", "Paradigm:", lang.Paradigm)
		fmt.Printf("  %-18s %s\n", "Compilation:", lang.Compilation)
		fmt.Printf("  %-18s %s\n", "Performance:", lang.Performance)
		fmt.Printf("  %-18s %s\n", "Concurrency:", lang.Concurrency)
		fmt.Printf("  %-18s %s\n", "Error Model:", lang.ErrorModel)

		fmt.Printf("  %-18s", "Ease of Learning:")
		fmt.Println(" " + bar(lang.LearnScore, 10, Green))
		fmt.Printf("  %-18s", "Speed Score:")
		fmt.Println(" " + bar(lang.SpeedScore, 10, col))
		fmt.Printf("  %-18s", "Ecosystem Score:")
		fmt.Println(" " + bar(lang.EcoScore, 10, Yellow))

		fmt.Printf("  %sUse Cases:%s\n", Bold, Reset)
		for _, uc := range lang.UseCases {
			fmt.Printf("    %s→%s %s\n", col, Reset, uc)
		}
		fmt.Printf("  %sIndonesian Companies:%s\n", Bold, Reset)
		fmt.Printf("    %s%s%s\n", Magenta, strings.Join(lang.Companies, ", "), Reset)
		fmt.Println()
	}
}

// ──────────────────────────────────────────
//  Mode 2 – Goroutine Benchmark Demo
// ──────────────────────────────────────────

func fakeWork(workerID int, tasks int, wg *sync.WaitGroup, results chan<- BenchResult) {
	defer wg.Done()
	start := time.Now()
	done := 0
	for i := 0; i < tasks; i++ {
		// Simulate CPU work
		time.Sleep(time.Duration(rand.Intn(5)+1) * time.Millisecond)
		done++
	}
	results <- BenchResult{
		WorkerID:  workerID,
		TasksDone: done,
		Duration:  time.Since(start),
		Language:  "Go",
	}
}

func showBenchmark() {
	printBanner()
	fmt.Printf("\n%s⚡  GOROUTINE CONCURRENCY DEMO%s\n", Bold+Cyan, Reset)
	fmt.Println("  Simulating 8 concurrent workers processing tasks in parallel...")
	fmt.Println(strings.Repeat("─", 72))

	const numWorkers = 8
	const tasksPerWorker = 10

	results := make(chan BenchResult, numWorkers)
	var wg sync.WaitGroup

	start := time.Now()
	for i := 1; i <= numWorkers; i++ {
		wg.Add(1)
		go fakeWork(i, tasksPerWorker, &wg, results)
		fmt.Printf("  %s[Go]%s Spawning goroutine #%d ...\n", Cyan, Reset, i)
	}

	// Close channel once all goroutines are done
	go func() {
		wg.Wait()
		close(results)
	}()

	fmt.Println()
	var totalTasks int
	for res := range results {
		bar := strings.Repeat("▓", res.TasksDone)
		fmt.Printf("  Worker #%d  %s%s%s  %d tasks in %s\n",
			res.WorkerID, Green, bar, Reset, res.TasksDone, res.Duration.Round(time.Millisecond))
		totalTasks += res.TasksDone
	}

	elapsed := time.Since(start)
	fmt.Println()
	fmt.Println(strings.Repeat("─", 72))
	fmt.Printf("  %s✅ Total tasks completed : %d%s\n", Bold+Green, totalTasks, Reset)
	fmt.Printf("  %s⏱  Total wall-clock time : %s%s\n", Bold+Yellow, elapsed.Round(time.Millisecond), Reset)
	fmt.Printf("  %s🚀 Why Go? — %d goroutines ran CONCURRENTLY with near-zero overhead!%s\n\n", Bold+Cyan, numWorkers, Reset)
}

// ──────────────────────────────────────────
//  Mode 3 – REST API Server
// ──────────────────────────────────────────

func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		next(w, r)
	}
}

func handleAll(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":    "ok",
		"source":    "LangStats Indonesia",
		"data":      languages,
		"timestamp": time.Now().Format(time.RFC3339),
	})
}

func handleByName(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/api/languages/")
	for _, lang := range languages {
		if strings.EqualFold(lang.Name, name) {
			json.NewEncoder(w).Encode(lang)
			return
		}
	}
	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Language not found"})
}

func handleCompare(w http.ResponseWriter, r *http.Request) {
	type CompareRow struct {
		Aspect string            `json:"aspect"`
		Values map[string]string `json:"values"`
	}
	rows := []CompareRow{
		{Aspect: "Paradigm", Values: map[string]string{"Golang": "Procedural + minimal OOP", "Python": "Multi-paradigm", "Java": "Classical OOP"}},
		{Aspect: "Performance", Values: map[string]string{"Golang": "Very Fast", "Python": "Moderate", "Java": "High"}},
		{Aspect: "Concurrency", Values: map[string]string{"Golang": "Goroutines + Channels", "Python": "AsyncIO / Threads", "Java": "Threads + Executor"}},
		{Aspect: "Compilation", Values: map[string]string{"Golang": "Native binary", "Python": "Interpreted", "Java": "JVM (bytecode)"}},
		{Aspect: "Error Model", Values: map[string]string{"Golang": "Explicit error returns", "Python": "Try-Except", "Java": "Try-Catch"}},
		{Aspect: "Deployment", Values: map[string]string{"Golang": "Single binary, no runtime", "Python": "Needs Python installed", "Java": "Needs JVM installed"}},
	}
	json.NewEncoder(w).Encode(map[string]interface{}{"comparison": rows})
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"service": "LangStats Indonesia API",
		"version": "1.0.0",
	})
}

func startServer(port string) {
	printBanner()
	fmt.Printf("\n%s🌐  REST API SERVER MODE%s\n\n", Bold+Blue, Reset)

	routes := []struct{ method, path, desc string }{
		{"GET", "/health", "Health check"},
		{"GET", "/api/languages", "Get all languages"},
		{"GET", "/api/languages/:name", "Get language by name (golang/python/java)"},
		{"GET", "/api/compare", "Side-by-side comparison table"},
	}

	fmt.Println("  Available endpoints:")
	for _, r := range routes {
		fmt.Printf("  %s%-6s%s  %shttp://localhost:%s%-30s%s %s\n",
			Green, r.method, Reset, Cyan, port, r.path, Reset, r.desc)
	}
	fmt.Println()
	fmt.Printf("  %s📡 Server listening on http://localhost:%s%s\n", Bold+Yellow, port, Reset)
	fmt.Printf("  %sTry: curl http://localhost:%s/api/languages | python3 -m json.tool%s\n\n", White, port, Reset)
	fmt.Printf("  Press %sCTRL+C%s to stop.\n\n", Bold, Reset)

	mux := http.NewServeMux()
	mux.HandleFunc("/health", corsMiddleware(handleHealth))
	mux.HandleFunc("/api/languages", corsMiddleware(handleAll))
	mux.HandleFunc("/api/languages/", corsMiddleware(handleByName))
	mux.HandleFunc("/api/compare", corsMiddleware(handleCompare))

	if err := http.ListenAndServe(":"+port, mux); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}

// ──────────────────────────────────────────
//  Mode 4 – Why Go? Summary
// ──────────────────────────────────────────

func showWhyGo() {
	printBanner()
	fmt.Printf("\n%s💡  WHY LEARN GOLANG?%s\n\n", Bold+Green, Reset)

	reasons := []struct {
		emoji, title, desc string
	}{
		{"🚀", "Blazing Fast Compilation", "Compiles in seconds. No waiting for slow builds."},
		{"⚡", "True Concurrency", "Goroutines are lightweight threads — you can run thousands with minimal memory."},
		{"📦", "Single Binary Output", "Deploy ONE file. No JVM, no Python runtime, no dependency hell."},
		{"🛠️ ", "Built-in Tooling", "`go fmt`, `go test`, `go build` — everything you need is included."},
		{"🌐", "Dominant in Cloud & DevOps", "Docker, Kubernetes, Terraform are all written in Go."},
		{"🏢", "Used by Top Indonesian Startups", "Gojek, Tokopedia, Grab, Halodoc — they all use Go in production."},
		{"📚", "Simple Syntax", "Fewer language features = easier to read and maintain code."},
		{"♻️ ", "Built-in Garbage Collector", "Memory is managed for you, unlike C/C++."},
	}

	for _, r := range reasons {
		fmt.Printf("  %s  %s%s%s\n", r.emoji, Bold+Cyan, r.title, Reset)
		fmt.Printf("      %s%s%s\n\n", White, r.desc, Reset)
	}

	fmt.Println(strings.Repeat("─", 72))
	fmt.Printf("\n  %s\"Go is designed for the kind of software Google builds:\n   large, distributed, written by many engineers.\" — Rob Pike%s\n\n",
		Magenta+Bold, Reset)
}

// ──────────────────────────────────────────
//  Main & Menu
// ──────────────────────────────────────────

func showHelp() {
	printBanner()
	fmt.Printf("\n  %sUsage:%s  go run main.go [command]\n\n", Bold, Reset)
	cmds := []struct{ cmd, desc string }{
		{"stats", "Show language comparison table with scores"},
		{"benchmark", "Run Goroutine concurrency demo"},
		{"server [port]", "Start REST API server (default port: 8080)"},
		{"why-go", "Show why Go is great for Indonesian devs"},
		{"help", "Show this help message"},
	}
	fmt.Println("  Commands:")
	for _, c := range cmds {
		fmt.Printf("    %s%-22s%s  %s\n", Cyan+Bold, c.cmd, Reset, c.desc)
	}
	fmt.Println()
	fmt.Println("  Examples:")
	fmt.Printf("    %sgo run main.go stats%s\n", Yellow, Reset)
	fmt.Printf("    %sgo run main.go benchmark%s\n", Yellow, Reset)
	fmt.Printf("    %sgo run main.go server 9090%s\n", Yellow, Reset)
	fmt.Printf("    %sgo run main.go why-go%s\n\n", Yellow, Reset)
}

func main() {
	rand.New(rand.NewSource(time.Now().UnixNano()))

	args := os.Args[1:]
	if len(args) == 0 {
		showHelp()
		return
	}

	switch args[0] {
	case "stats":
		showStats()
	case "benchmark":
		showBenchmark()
	case "server":
		port := "8080"
		if len(args) > 1 {
			port = args[1]
		}
		startServer(port)
	case "why-go":
		showWhyGo()
	case "help", "--help", "-h":
		showHelp()
	default:
		fmt.Printf("\n  %sUnknown command: %s%s\n", Red, args[0], Reset)
		showHelp()
		os.Exit(1)
	}
}
