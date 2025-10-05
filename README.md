# P2P File Share

A production-ready P2P file sharing application built with Go and libp2p.

## Architecture

```
├── cmd/
│   └── server/          # Main application entry point
├── pkg/
│   ├── p2p/            # P2P networking logic
│   └── api/            # REST API handlers
├── frontend-example.html # Simple web frontend
└── go.mod              # Go module dependencies
```

## Features

- **P2P Networking**: Direct peer-to-peer file sharing using libp2p
- **mDNS Discovery**: Automatic peer discovery on local network
- **Direct Connection**: Connect via IP address/multiaddress
- **REST API**: HTTP API for frontend integration
- **Web Interface**: Simple HTML frontend example

## API Endpoints

- `GET /api/v1/node/info` - Get node information
- `GET /api/v1/peers` - List discovered peers
- `POST /api/v1/connect` - Connect to a peer via multiaddress
- `POST /api/v1/request-file` - Request a file from a peer

## Usage

### Start the server:
```bash
go run cmd/server/main.go -port=8080
```

### Use the web interface:
Open `frontend-example.html` in your browser

### CLI mode (legacy):
```bash
# Sender
go run main.go -mode=send -file=test.txt

# Receiver via mDNS discovery
go run main.go -mode=recv -peer=12D3KooW... -file=test.txt

# Receiver via direct connection
go run main.go -mode=recv -addr=/ip4/127.0.0.1/tcp/12345/p2p/12D3KooW... -file=test.txt
```

## Production Considerations

1. **Security**: Add authentication, encryption, and input validation
2. **File Management**: Implement proper file storage and metadata handling
3. **Error Handling**: Add comprehensive error handling and logging
4. **Monitoring**: Add metrics and health checks
5. **Configuration**: Use environment variables and config files
6. **Database**: Add persistence for peer information and file metadata