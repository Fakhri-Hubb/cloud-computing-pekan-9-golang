package main

import (
	"fmt"
	"log"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, "index.html")
}

func greetHandler(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "World"
	}

	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-XSS-Protection", "1; mode=block")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self' 'unsafe-inline' https://challenges.cloudflare.com; frame-src https://challenges.cloudflare.com; style-src 'self' 'unsafe-inline' https://fonts.googleapis.com; font-src https://fonts.gstatic.com;")
	w.Header().Set("Content-Type", "application/json")
	
	fmt.Fprintf(w, `{"message": "Hello, %s! Welcome to the world."}`, name)
}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/api/greet", greetHandler)

	port := ":8080"
	fmt.Println("==================================================")
	fmt.Println(" Server Tugas Pekan 9 - Cloud Computing")
	fmt.Printf(" http://localhost%s\n", port)
	fmt.Println("==================================================")

	if err := http.ListenAndServe(port, nil); err != nil {
		log.Fatal(err)
	}
}
