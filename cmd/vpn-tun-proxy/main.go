package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/alimohseni/vpn-tun-proxy/internal/config"
	"github.com/alimohseni/vpn-tun-proxy/internal/orchestrator"
)

var (
	// These will be set by build flags
	Version   = "dev"
	BuildTime = "unknown"
)

func main() {
	// Parse command line flags
	configPath := flag.String("config", "", "path to configuration file")
	showVersion := flag.Bool("version", false, "show version information")
	flag.Parse()
	
	// Show version
	if *showVersion {
		fmt.Printf("VPN TUN Proxy\n")
		fmt.Printf("Version: %s\n", Version)
		fmt.Printf("Build Time: %s\n", BuildTime)
		os.Exit(0)
	}
	
	// Print banner
	printBanner()
	
	// Load configuration
	fmt.Println("Loading configuration...")
	cfg, err := config.Load(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load configuration: %v\n", err)
		os.Exit(1)
	}
	
	// Create orchestrator
	fmt.Println("Initializing components...")
	orch, err := orchestrator.New(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create orchestrator: %v\n", err)
		os.Exit(1)
	}
	
	// Start all components
	if err := orch.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start: %v\n", err)
		os.Exit(1)
	}
	
	// Wait for termination signal
	orch.WaitForSignal()
	
	// Graceful shutdown
	if err := orch.Stop(); err != nil {
		fmt.Fprintf(os.Stderr, "Error during shutdown: %v\n", err)
		os.Exit(1)
	}
	
	fmt.Println("Goodbye!")
}

func printBanner() {
	banner := `
╦  ╦╔═╗╔╗╔  ╔╦╗╦ ╦╔╗╔  ╔═╗╦═╗╔═╗═╗ ╦╦ ╦
╚╗╔╝╠═╝║║║   ║ ║ ║║║║  ╠═╝╠╦╝║ ║╔╩╦╝╚╦╝
 ╚╝ ╩  ╝╚╝   ╩ ╚═╝╝╚╝  ╩  ╩╚═╚═╝╩ ╚═ ╩ 
`
	fmt.Println(banner)
	fmt.Printf("Version: %s | Build: %s\n\n", Version, BuildTime)
}

