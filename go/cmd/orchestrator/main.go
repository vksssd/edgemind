package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"google.golang.org/grpc"
)

var (
	configPath = flag.String("config", "config/edgemind.yaml", "Path to configuration file")
	sockPath   = flag.String("sock", "/tmp/edgemind-orchestrator.sock", "Unix socket path")
)

func main() {
	flag.Parse()

	// Load configuration
	log.Printf("Loading configuration from %s", *configPath)
	// TODO: Implement configuration loading

	// Remove existing socket file if it exists
	if err := os.RemoveAll(*sockPath); err != nil {
		log.Fatalf("Failed to remove existing socket: %v", err)
	}

	// Create Unix domain socket listener
	listener, err := net.Listen("unix", *sockPath)
	if err != nil {
		log.Fatalf("Failed to listen on socket: %v", err)
	}
	defer listener.Close()

	// Create gRPC server
	grpcServer := grpc.NewServer()
	// TODO: Register orchestrator service

	log.Printf("Orchestrator listening on %s", *sockPath)

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM, syscall.SIGHUP)

	go func() {
		sig := <-sigChan
		fmt.Printf("\nReceived signal: %v\n", sig)
		
		if sig == syscall.SIGHUP {
			log.Println("Reloading configuration...")
			// TODO: Implement hot reload
		} else {
			log.Println("Shutting down gracefully...")
			grpcServer.GracefulStop()
		}
	}()

	// Start serving
	if err := grpcServer.Serve(listener); err != nil {
		log.Fatalf("Failed to serve: %v", err)
	}
}
