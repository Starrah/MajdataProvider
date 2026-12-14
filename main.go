package main

import (
	"log"
	"net/http"
	"net/url"
	"os"
	"strings"
)

func main() {
	log.SetOutput(os.Stdout)
	log.SetFlags(log.LstdFlags | log.Lshortfile)
	cdnBaseURL := strings.TrimSpace(os.Getenv("CHART_CDN_BASE_URL"))
	if cdnBaseURL == "" {
		log.Print("startup_error CHART_CDN_BASE_URL is required")
		os.Exit(1)
	}
	cdnURL, err := url.Parse(cdnBaseURL)
	if err != nil || (cdnURL.Scheme != "http" && cdnURL.Scheme != "https") || cdnURL.Host == "" || cdnURL.RawQuery != "" || cdnURL.Fragment != "" {
		log.Print("startup_error CHART_CDN_BASE_URL must be an absolute HTTP(S) URL without query or fragment")
		os.Exit(1)
	}
	if err := buildManifest("."); err != nil {
		log.Printf("startup_error err=%v", err)
		os.Exit(1)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/api/maichart/list", serveChartList("."))
	mux.HandleFunc("/api/maichart/", serveChartFile(".", cdnBaseURL))
	addr := strings.TrimSpace(os.Getenv("ADDR"))
	if addr == "" {
		addr = ":8080"
	}
	log.Printf("startup addr=%s", addr)
	if err := http.ListenAndServe(addr, mux); err != nil {
		log.Printf("startup_error err=%v", err)
		os.Exit(1)
	}
}
