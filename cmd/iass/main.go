package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"

	"intelligent-agent-simulation/interfaces/terminal"
	"intelligent-agent-simulation/internal/api"
)

func main() {
	mode := flag.String("mode", "terminal", "Run mode: terminal or web")
	address := flag.String("addr", ":8080", "HTTP server address")
	flag.Parse()

	switch *mode {
	case "terminal":
		terminal.Run()
	case "web":
		handler := api.NewHandler()
		fmt.Println("IASS dashboard is running at http://localhost" + *address)
		log.Fatal(http.ListenAndServe(*address, handler))
	default:
		log.Fatalf("unknown mode %q; use -mode terminal or -mode web", *mode)
	}
}
