package main

import (
	"flag"
	"fmt"
	"log"
	"p2p-file-share/pkg/api"
	"p2p-file-share/pkg/p2p"

	"github.com/libp2p/go-libp2p/core/peer"
)

func main() {
	port := flag.String("port", "8080", "HTTP server port")
	flag.Parse()

	// Create API server first (will be updated with callbacks)
	var server *api.Server
	
	// Create P2P node with callbacks
	callbacks := p2p.NodeCallbacks{
		OnPeerFound: func(pi peer.AddrInfo) {
			fmt.Printf("Found peer: %s\n", pi.ID.String())
			if server != nil {
				server.AddNotification("Peer connected: " + pi.ID.String()[:12] + "...")
			}
		},
		OnFileReceived: func(filename string, success bool) {
			if success {
				fmt.Printf("File received: %s\n", filename)
				if server != nil {
					server.AddNotification("✅ File received: " + filename)
				}
			} else {
				fmt.Printf("Failed to receive file: %s\n", filename)
				if server != nil {
					server.AddNotification("❌ Failed to receive: " + filename)
				}
			}
		},
		OnFileSent: func(filename string, success bool) {
			if success {
				fmt.Printf("File sent: %s\n", filename)
				if server != nil {
					server.AddNotification("📤 File sent: " + filename)
				}
			} else {
				fmt.Printf("Failed to send file: %s\n", filename)
				if server != nil {
					server.AddNotification("❌ Failed to send: " + filename)
				}
			}
		},
		OnFileRequested: func(filename string) {
			fmt.Printf("File requested: %s\n", filename)
			if server != nil {
				server.AddNotification("📥 File requested: " + filename)
			}
		},
	}

	node, err := p2p.NewNode(callbacks)
	if err != nil {
		log.Fatal("Failed to create P2P node:", err)
	}
	defer node.Close()

	id, addrs := node.GetInfo()
	fmt.Printf("P2P Node started\n")
	fmt.Printf("Peer ID: %s\n", id)
	fmt.Printf("Listening on: %v\n", addrs)

	// Create and start HTTP server
	server = api.NewServer(node)
	router := server.SetupRoutes()

	fmt.Printf("HTTP server starting on port %s\n", *port)
	fmt.Printf("API endpoints available at http://localhost:%s/api/v1/\n", *port)
	
	log.Fatal(router.Run(":" + *port))
}