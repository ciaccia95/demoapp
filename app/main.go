package main

import (
	"database/sql"
	"embed"
	"encoding/json"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/lib/pq"
)

//go:embed templates/*.html static/*
var content embed.FS

var (
	db			*sql.DB
	hostname 	string
	version		= "1.0.0"
)

type PageData struct {
	Hostname	string
	Uptime		string
	Timestamp	string
	Version		string
	DBConnected	bool
	Visitors	[]Visitor
	PodInfo		PodInfo
}

type Visitor struct {
	ID			int
	IP			string
	Timestamp	time.Time
}

type PodInfo struct {
	Name		string
	Namespace	string
	NodeName	string
}

func main() {
	var err error
	hostname, _ = os.Hostname()
	startTime := time.Now()

	// Initialize DB if configured
	if dbHost := os.Getenv("DB_HOST"); dbHost != "" {
		if err = initDB(); err != nil {
			log.Printf("DB connection failed: %v (continuing without DB)", err)
		} else {
			log.Printf("Connected to PostgreSQL")
			defer db.Close()
		}
	} else {
		log.Printf("DB_HOST not set, running without database")
	}

	// Template parsing
	tmpl := template.Must(template.ParseFS(content, "templates/*.html"))

	// Routes
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		uptime := time.Since(startTime).Round(time.Second)

		data := PageData{
			Hostname:		hostname,
			Uptime:			uptime.String(),
			Timestamp:		time.Now().Format("2006-01-02 15:04:05"),
			Version:		version,
			DBConnected:	db != nil,
			PodInfo:		PodInfo{
				Name:		os.Getenv("POD_NAME"),
				Namespace:	os.Getenv("POD_NAMESPACE"),
				NodeName:	os.Getenv("NODE_NAME"),
			},
		}

		// Record visitors in DB if it exists
		if db != nil {
			if err := recordVisit(r.RemoteAddr); err != nil {
				log.Printf("Error recording visit: %v", err)
			}
			data.Visitors, _ = getRecentVisitors(10)
		}

		// Content negotiation: JSON per CLI/curl, HTML per browser
		acceptHeader := r.Header.Get("Accept")
		userAgent := r.Header.Get("User-Agent")

		// se richiesta da curl, wget, httpie o richiede esplicitamente JSON
		isCLI := (acceptHeader != "" && !contains(acceptHeader, "text/html")) ||
			contains(userAgent, "curl") ||
			contains(userAgent, "wget") ||
			contains(userAgent, "HTTPie") ||
			contains(acceptHeader, "application/json")

		if isCLI {
			// Risposta JSON per CLI
			w.Header().Set("Content-Type", "application/json; charset=utf-8")
			renderJSON(w, data)
		} else {
			// Risposta HTML per browser
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			if err := tmpl.ExecuteTemplate(w, "index.html", data); err != nil {
				log.Printf("Template error: %v", err)
				http.Error(w, "Internal Server Error", 500)
			}
		}

		log.Printf("Request from %s - Pod: %s (CLI: %v)", r.RemoteAddr, hostname, isCLI)
	})

	// Static files
	http.Handle("/static/", http.FileServer(http.FS(content)))

	// Health endpoints
	http.HandleFunc("/health/live", livenessProbe)
	http.HandleFunc("/health/ready", readinessProbe)
	http.HandleFunc("/health/startup", startupProbe)

	// API endpoints
	http.HandleFunc("/api/stats", statsHandler)

	port := getEnv("PORT", "8080")
	log.Printf("Server v%s starting on port %s...", version, port)
	log.Printf("Pod: %s", hostname)

	if err := http.ListenAndServe(":"+port, nil); err !=nil {
		log.Fatal(err)
	}
}

func initDB() error {
	connStr := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=disable",
		os.Getenv("DB_HOST"),
		getEnv("DB_PORT", "5432"),
		getEnv("DB_USER", "demo"),
		os.Getenv("DB_PASSWORD"),
		getEnv("DB_NAME", "demodb"),
	)

	var err error
	db, err = sql.Open("postgres", connStr)
	if err != nil {
		return err
	}

	// Test connection
	if err = db.Ping(); err != nil {
		return err
	}

	// Create table if not exists
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS visitors (
			id SERIAL PRIMARY KEY,
			ip VARCHAR(50),
			visited_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)

	return err
}

func recordVisit(ip string) error {
	if db == nil {
		return nil
	}

	_, err := db.Exec("INSERT INTO visitors (ip) VALUES ($1)", ip)
	return err
}

func recording(ip string) error {
	if db == nil {
		return nil
	}

	_, err := db.Exec("INSERT INTO visitors (ip) VALUES ($1)", ip)
	return err
}

func getRecentVisitors(limit int) ([]Visitor, error) {
	if db == nil {
		return nil, nil
	}

	rows, err := db.Query(
		"SELECT id, ip, visited_at FROM visitors ORDER BY visited_at DESC LIMIT $1",
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var visitors []Visitor
	for rows.Next() {
		var v Visitor
		if err := rows.Scan(&v.ID, &v.IP, &v.Timestamp); err != nil {
			continue
		}
		visitors = append(visitors, v)
	}

	return visitors, nil
}

func livenessProbe(w http.ResponseWriter, r *http.Request) {
	// is Pod alive?
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "ALIVE")
}

func readinessProbe(w http.ResponseWriter, r *http.Request) {
	// Is Pod ready to recive traffic?
	// Verify dependencies
	if db != nil {
		if err := db.Ping(); err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			fmt.Fprint(w, "DB_NOT_READY")
			return
		}
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "READY")
}

func startupProbe(w http.ResponseWriter, r *http.Request) {
	// Does Pod completed init?
	w.WriteHeader(http.StatusOK)
	fmt.Fprint(w, "STARTED")
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	stats := fmt.Sprintf(`{
		"hostname": "%s",
		"version": "%s",
		"db_connected": %t,
		"pod_name": "%s",
		"namespace": "%s",
		"node": "%s"
	}`,
		hostname,
		version,
		db != nil,
		os.Getenv("POD_NAME"),
		os.Getenv("POD_NAMESPACE"),
		os.Getenv("NODE_NAME"),
	)

	fmt.Fprint(w, stats)
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}
