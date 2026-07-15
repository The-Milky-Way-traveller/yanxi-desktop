package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"

	"yanxipro/source/modules/agent"
	"yanxipro/source/modules/api"
	"yanxipro/source/modules/config"
	"yanxipro/source/modules/db"
	"yanxipro/source/modules/history"
	"yanxipro/source/modules/mcpclient"
	"yanxipro/source/modules/message"
	"yanxipro/source/modules/permission"
	"yanxipro/source/modules/pubsub"
	"yanxipro/source/modules/session"
	"yanxipro/source/modules/tools"
)

func main() {
	port := flag.Int("port", 8000, "HTTP server port")
	flag.Parse()

	fmt.Printf("🔧 yanxipro-backend starting on port %d...\n", *port)

	// 1. Config
	workingDir, _ := os.Getwd()
	debug := os.Getenv("YANXIPRO_DEBUG") == "true"
	cfg, err := config.Load(workingDir, debug)
	if err != nil {
		fmt.Printf("Warning: config: %v (using defaults)\n", err)
	}

	// 2. Database
	database, err := db.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "DB init failed: %v\n", err)
		os.Exit(1)
	}
	defer database.Close()

	// 3. PubSub broker for permission events
	permBroker := pubsub.NewBroker[permission.PermissionRequest]()

	// 4. Services
	ctx := context.Background()
	msgSvc := message.NewService(database)
	sessSvc := session.NewService(database)
	histSvc := history.NewService(database)
	permSvc := permission.NewPermissionService()

	// 5. MCP Client
	mcpPath := os.Getenv("YANXIPRO_MCP_PATH")
	if mcpPath == "" {
		mcpPath = "yanxi-mcp.exe"
	}
	mcpCli := mcpclient.NewMCPClient(mcpPath)
	if err := mcpCli.Connect(); err != nil {
		fmt.Printf("Warning: MCP connect (%s): %v\n", mcpPath, err)
	}
	defer mcpCli.Stop()

	// 5. Tool Set
	toolSet := tools.New(permSvc, cfg)

	// 6. Agent
	agentSvc, err := agent.NewAgent(ctx, sessSvc, msgSvc, toolSet, permSvc)
	if err != nil {
		fmt.Printf("Warning: agent init: %v\n", err)
	}

	// 7. Start HTTP API Server
	server := api.NewServer(*port, cfg, database, msgSvc, sessSvc, histSvc, permSvc, permBroker, mcpCli, agentSvc)

	// Handle graceful shutdown
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		log.Println("Shutting down...")
		database.Close()
		mcpCli.Stop()
		os.Exit(0)
	}()

	log.Printf("yanxipro-backend listening on :%d", *port)
	if err := server.Start(); err != nil {
		fmt.Fprintf(os.Stderr, "Server error: %v\n", err)
		os.Exit(1)
	}
}
