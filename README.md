# P2P File Share

A production-ready P2P file sharing application built with Go and libp2p that works completely offline.

## 🚀 Key Features

- **Zero-config file sharing** - No setup required, just run and share
- **Works completely offline** - No internet connection needed
- **Automatic peer discovery** via mDNS on local networks
- **Selective file sharing** - Send to all peers or specific ones
- **Real-time notifications** - See file transfers as they happen
- **Web interface** - Easy drag-and-drop file sharing
- **Cross-platform** - Works on Windows, Mac, Linux
- **Docker support** - Simulate multiple devices easily

## Architecture

```
├── cmd/server/          # Main application entry point
├── pkg/
│   ├── p2p/            # P2P networking logic
│   └── api/            # REST API handlers
├── downloads/           # Received files directory (auto-created)
├── frontend-example.html # Web interface
├── docker-compose.yml   # Multi-peer Docker setup
└── Dockerfile          # Container configuration
```

## Quick Start

### Option 1: Local Development
```bash
# Terminal 1
go run cmd/server/main.go -port=8080

# Terminal 2  
go run cmd/server/main.go -port=8081

# Open browsers
# http://localhost:8080
# http://localhost:8081
```

### Option 2: Docker (Simulate Multiple Devices)
```bash
# Start 3 P2P peers
docker-compose up --build

# Access each peer
# http://localhost:8080 (peer1)
# http://localhost:8081 (peer2) 
# http://localhost:8082 (peer3)
```

## How It Works

1. **Start the application** on each device
2. **Peers automatically discover** each other via mDNS
3. **Upload files** through web interface
4. **Files automatically share** with connected peers
5. **Received files** saved to `downloads/` directory

## File Management

- **Uploaded files**: Saved in current directory
- **Received files**: Automatically saved to `downloads/` folder
- **File organization**: Clean separation of sent vs received files
- **No size limits**: Limited only by available disk space

## API Endpoints

- `GET /api/v1/node/info` - Get node information and addresses
- `GET /api/v1/peers` - List discovered peers
- `GET /api/v1/notifications` - Get recent file transfer notifications
- `POST /api/v1/connect` - Connect to peer via multiaddress
- `POST /api/v1/send-file` - Upload file (broadcast to all peers)
- `POST /api/v1/send-to-peer` - Send file to specific peer
- `POST /api/v1/request-file` - Request specific file from peer

## Use Cases

- **Conference rooms** - Share presentations without WiFi passwords
- **Remote locations** - File sharing without internet
- **Secure environments** - Air-gapped file transfers
- **Development teams** - Quick file sharing between laptops
- **Field work** - Share data between devices offline

## Network Requirements

- **Same local network** (WiFi, Ethernet, or mobile hotspot)
- **No internet required** - works completely offline
- **No port forwarding** - automatic NAT traversal
- **No central server** - pure peer-to-peer architecture

## Production Enhancements

### Current Status: ✅ Production Ready for Local Networks

### Recommended Additions:
1. **Authentication** - Add user authentication and access control
2. **Encryption** - End-to-end encryption for sensitive files
3. **File Metadata** - Track file versions, checksums, timestamps
4. **Progress Tracking** - Upload/download progress bars
5. **Resume Capability** - Resume interrupted large file transfers
6. **File Indexing** - Search and browse available files
7. **Bandwidth Control** - Rate limiting and QoS
8. **Logging & Monitoring** - Comprehensive audit trails

## Technical Details

- **Built with**: Go 1.21+ and libp2p
- **Discovery**: mDNS for automatic peer finding
- **Transport**: TCP with NAT traversal
- **Architecture**: Modular, production-ready code structure
- **File Size**: No artificial limits (system memory/disk dependent)
- **Concurrency**: Thread-safe operations with proper locking

## Contributing

Pull requests welcome! Areas for contribution:
- Security enhancements
- UI/UX improvements  
- Mobile app development
- Performance optimizations
- Additional network protocols