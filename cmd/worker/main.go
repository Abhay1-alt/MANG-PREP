// Mango Prep Sandbox Worker
//
// Standalone HTTP server that executes untrusted user code in isolated
// Docker containers. Each execution creates a temporary container with
// resource limits, runs the code, captures output, and tears down.
package main

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"
)

const defaultPort = "8081"

// ExecutionRequest from the API server.
type ExecutionRequest struct {
	Language      string `json:"language"`
	Code          string `json:"code"`
	Stdin         string `json:"stdin"`
	TimeoutMS     int    `json:"timeout_ms"`
	MemoryLimitMB int    `json:"memory_limit_mb"`
}

// ExecutionResult returned to the API server.
type ExecutionResult struct {
	Stdout    string `json:"stdout"`
	Stderr    string `json:"stderr"`
	ExitCode  int    `json:"exit_code"`
	RuntimeMS int    `json:"runtime_ms"`
	MemoryKB  int    `json:"memory_kb"`
	Error     string `json:"error,omitempty"`
}

// Language configurations
var languageConfigs = map[string]struct {
	Image   string
	Cmd     func(string) []string
	FileExt string
}{
	"python": {
		Image:   "python:3.12-alpine",
		Cmd:     func(f string) []string { return []string{"python3", f} },
		FileExt: ".py",
	},
	"javascript": {
		Image:   "node:20-alpine",
		Cmd:     func(f string) []string { return []string{"node", f} },
		FileExt: ".js",
	},
	"go": {
		Image:   "golang:1.22-alpine",
		Cmd:     func(f string) []string { return []string{"go", "run", f} },
		FileExt: ".go",
	},
	"cpp": {
		Image:   "gcc:13",
		Cmd:     func(f string) []string { return []string{"sh", "-c", fmt.Sprintf("g++ -o /tmp/a.out %s && /tmp/a.out", f)} },
		FileExt: ".cpp",
	},
	"java": {
		Image: "eclipse-temurin:21-alpine",
		Cmd: func(f string) []string {
			return []string{"sh", "-c", fmt.Sprintf("javac %s && java -cp /tmp Main", f)}
		},
		FileExt: ".java",
	},
}

var logger *slog.Logger

func main() {
	logger = slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	port := os.Getenv("PORT")
	if port == "" {
		port = defaultPort
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /execute", handleExecute)
	mux.HandleFunc("GET /health", handleHealth)

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      mux,
		ReadTimeout:  30 * time.Second,
		WriteTimeout: 60 * time.Second,
	}

	go func() {
		logger.Info("sandbox worker starting", "port", port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("server error", "error", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("sandbox worker stopped")
}

func handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func handleExecute(w http.ResponseWriter, r *http.Request) {
	var req ExecutionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeErr(w, http.StatusBadRequest, "invalid request: "+err.Error())
		return
	}

	langConfig, ok := languageConfigs[req.Language]
	if !ok {
		writeErr(w, http.StatusBadRequest, "unsupported language: "+req.Language)
		return
	}

	if req.TimeoutMS <= 0 {
		req.TimeoutMS = 10000
	}
	if req.MemoryLimitMB <= 0 {
		req.MemoryLimitMB = 256
	}

	// Create temp directory for the code file
	tmpDir, err := os.MkdirTemp("", "mangoprep-exec-*")
	if err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to create temp dir")
		return
	}
	defer os.RemoveAll(tmpDir)

	// Determine filename
	filename := "solution" + langConfig.FileExt
	if req.Language == "java" {
		filename = "Main.java"
	}

	codePath := filepath.Join(tmpDir, filename)
	if err := os.WriteFile(codePath, []byte(req.Code), 0644); err != nil {
		writeErr(w, http.StatusInternalServerError, "failed to write code file")
		return
	}

	// Build docker run command
	containerFile := "/tmp/" + filename
	timeoutSec := req.TimeoutMS / 1000
	if timeoutSec < 1 {
		timeoutSec = 1
	}

	args := []string{
		"run", "--rm",
		"--network", "none",
		"--memory", fmt.Sprintf("%dm", req.MemoryLimitMB),
		"--cpus", "1",
		"--pids-limit", "64",
		"--read-only",
		"--tmpfs", "/tmp:rw,noexec,nosuid,size=64m",
		"-v", fmt.Sprintf("%s:%s:ro", codePath, containerFile),
		langConfig.Image,
	}
	args = append(args, langConfig.Cmd(containerFile)...)

	start := time.Now()

	cmd := exec.Command("docker", args...)
	cmd.Stdin = strings.NewReader(req.Stdin)

	var stdout, stderr strings.Builder
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Set up timeout
	done := make(chan error, 1)
	go func() {
		done <- cmd.Run()
	}()

	var exitCode int
	select {
	case err := <-done:
		if err != nil {
			if exitErr, ok := err.(*exec.ExitError); ok {
				exitCode = exitErr.ExitCode()
			} else {
				exitCode = -1
			}
		}
	case <-time.After(time.Duration(timeoutSec) * time.Second):
		if cmd.Process != nil {
			cmd.Process.Kill()
		}
		result := ExecutionResult{
			Stderr:    "time limit exceeded",
			ExitCode:  -1,
			RuntimeMS: int(time.Since(start).Milliseconds()),
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(result)
		return
	}

	elapsed := time.Since(start)

	result := ExecutionResult{
		Stdout:    stdout.String(),
		Stderr:    stderr.String(),
		ExitCode:  exitCode,
		RuntimeMS: int(elapsed.Milliseconds()),
		MemoryKB:  0, // Docker stats would be needed for accurate memory reporting
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)

	logger.Info("execution completed",
		"language", req.Language,
		"exit_code", exitCode,
		"runtime_ms", result.RuntimeMS,
	)
}

func writeErr(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ExecutionResult{Error: message, ExitCode: -1})
}
