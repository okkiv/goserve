package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"
)

// loggingResponseWriter wraps http.ResponseWriter to capture the status code.
type loggingResponseWriter struct {
	http.ResponseWriter
	statusCode int
}

func (lrw *loggingResponseWriter) WriteHeader(code int) {
	lrw.statusCode = code
	lrw.ResponseWriter.WriteHeader(code)
}

// loggingMiddleware logs method, path, status code, and duration for each request.
func loggingMiddleware(next http.Handler, logger *log.Logger) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		wrapped := &loggingResponseWriter{ResponseWriter: w, statusCode: http.StatusOK}
		next.ServeHTTP(wrapped, r)
		duration := time.Since(start)
		logger.Printf("%s %s %d %s", r.Method, r.URL.Path, wrapped.statusCode, duration)
	})
}

func main() {
	// Parse command-line flags
	folder := flag.String("folder", "www", "Directory to serve files from")
	index := flag.String("index", "", "Index file to serve as fallback for / (served from --folder)")
	port := flag.Int("port", 8080, "Port to listen on")
	logFlag := flag.String("log", "", "Log file path (empty = stdout)")
	flag.Parse()

	// Set up logging
	var logger *log.Logger
	if *logFlag == "" {
		logger = log.New(os.Stdout, "", log.LstdFlags)
	} else {
		logFile, err := os.OpenFile(*logFlag, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to open log file: %v\n", err)
			os.Exit(1)
		}
		defer logFile.Close()
		logger = log.New(logFile, "", log.LstdFlags)
	}

	// Resolve the serving directory
	serveDir := *folder
	absDir, err := filepath.Abs(serveDir)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Invalid folder path: %v\n", err)
		os.Exit(1)
	}

	// Verify the directory exists
	if info, err := os.Stat(absDir); err != nil || !info.IsDir() {
		fmt.Fprintf(os.Stderr, "Directory '%s' does not exist or is not a directory\n", absDir)
		os.Exit(1)
	}

	// Create the file server
	fileServer := http.FileServer(http.Dir(absDir))

	// Build the handler chain
	var handler http.Handler

	if *index != "" {
		// Index mode: serve the index file for "/", otherwise fall through to file server
		indexPath := filepath.Join(absDir, *index)
		if _, err := os.Stat(indexPath); err != nil {
			fmt.Fprintf(os.Stderr, "Index file '%s' not found in '%s'\n", *index, absDir)
			os.Exit(1)
		}

		handler = http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				http.ServeFile(w, r, indexPath)
				return
			}
			fileServer.ServeHTTP(w, r)
		})
		logger.Printf("Serving index file '%s' as fallback for / from directory: %s", *index, absDir)
	} else {
		handler = fileServer
		logger.Printf("Serving directory listing from: %s", absDir)
	}

	// Wrap with logging middleware
	handler = loggingMiddleware(handler, logger)

	// Start the server
	addr := fmt.Sprintf(":%d", *port)
	logger.Printf("Listening on http://localhost%s", addr)
	if err := http.ListenAndServe(addr, handler); err != nil {
		logger.Fatalf("Server error: %v", err)
	}
}
