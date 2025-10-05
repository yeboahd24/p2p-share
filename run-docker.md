# Docker P2P File Sharing Setup

## Quick Start

### 1. Build and Run Multiple Peers
```bash
docker-compose up --build
```

This starts 3 P2P nodes:
- **Peer 1**: http://localhost:8080
- **Peer 2**: http://localhost:8081  
- **Peer 3**: http://localhost:8082

### 2. Test File Sharing
1. Open 3 browser tabs for each peer
2. Upload files on any peer
3. Watch automatic discovery and file sharing
4. Use "Send File to This Peer" for selective sharing

### 3. Run Individual Containers
```bash
# Build the image
docker build -t p2p-file-share .

# Run individual peers
docker run -p 8080:8080 --name peer1 p2p-file-share
docker run -p 8081:8080 --name peer2 p2p-file-share
docker run -p 8082:8080 --name peer3 p2p-file-share
```

### 4. Mixed Local + Docker Setup
```bash
# Run local instance
go run cmd/server/main.go -port=8080

# Run Docker peers
docker run -p 8081:8080 --network=host p2p-file-share
docker run -p 8082:8080 --network=host p2p-file-share
```

## Network Discovery

The containers use a shared Docker network (`p2p-network`) which allows:
- **mDNS discovery** between containers
- **Direct P2P connections** 
- **File sharing** without external dependencies

## Simulated Multi-Device Environment

This setup simulates:
- ✅ **Multiple laptops** on same WiFi
- ✅ **Conference room** file sharing
- ✅ **Offline P2P** networking
- ✅ **Selective file** distribution

Perfect for testing P2P scenarios without needing multiple physical devices!

## Cleanup
```bash
docker-compose down
docker system prune -f
```