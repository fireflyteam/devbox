package main

import (
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"devbox-desktop/internal/api"
	"devbox-desktop/internal/sync"
)

func main() {
	server := flag.String("server", "http://localhost:8080", "DevBox server URL")
	email := flag.String("email", "", "User email")
	password := flag.String("password", "", "User password")
	workspace := flag.String("workspace", "", "Workspace ID")
	folder := flag.String("folder", "", "Local folder to sync")
	flag.Parse()

	if *email == "" || *password == "" || *workspace == "" || *folder == "" {
		fmt.Println("Usage: sync -email=user@example.com -password=secret -workspace=uuid -folder=/path/to/folder")
		os.Exit(1)
	}

	client := api.NewClient(*server)
	fmt.Println("Logging in...")
	if _, err := client.Login(*email, *password); err != nil {
		fmt.Println("Login failed:", err)
		os.Exit(1)
	}
	fmt.Println("Logged in")

	engine := sync.NewEngine(client, *workspace, *folder)
	if err := engine.Start(); err != nil {
		fmt.Println("Failed to start sync:", err)
		os.Exit(1)
	}

	fmt.Printf("Syncing workspace %s to %s\n", *workspace, *folder)
	fmt.Println("Press Ctrl+C to stop")

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-sig:
			fmt.Println("\nStopping...")
			engine.Stop()
			return
		case <-ticker.C:
			fmt.Println("Status:", engine.Status())
		}
	}
}
