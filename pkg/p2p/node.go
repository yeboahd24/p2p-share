package p2p

import (
	"context"
	"io"
	"os"
	"sync"

	"github.com/libp2p/go-libp2p"
	"github.com/libp2p/go-libp2p/core/host"
	"github.com/libp2p/go-libp2p/core/network"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/libp2p/go-libp2p/core/protocol"
	mdns "github.com/libp2p/go-libp2p/p2p/discovery/mdns"
)

const ProtocolID = protocol.ID("/file-share/1.0.0")

type Node struct {
	Host        host.Host
	mdnsService mdns.Service
	peers       map[string]peer.AddrInfo
	peersMutex  sync.RWMutex
	callbacks   NodeCallbacks
}

type NodeCallbacks struct {
	OnPeerFound      func(peer.AddrInfo)
	OnFileReceived   func(filename string, success bool)
	OnFileSent       func(filename string, success bool)
	OnFileRequested  func(filename string)
}

type discoveryNotifee struct {
	node *Node
}

func (n *discoveryNotifee) HandlePeerFound(pi peer.AddrInfo) {
	// Don't add ourselves as a peer
	if pi.ID == n.node.Host.ID() {
		return
	}
	
	n.node.peersMutex.Lock()
	n.node.peers[pi.ID.String()] = pi
	n.node.peersMutex.Unlock()
	
	if n.node.callbacks.OnPeerFound != nil {
		n.node.callbacks.OnPeerFound(pi)
	}
	
	// Auto-connect to discovered peer
	if err := n.node.Host.Connect(context.Background(), pi); err == nil {
		// Automatically request available files
		go n.node.RequestAllFiles(pi.ID.String())
	}
}

func NewNode(callbacks NodeCallbacks) (*Node, error) {
	h, err := libp2p.New(
		libp2p.ListenAddrStrings("/ip4/0.0.0.0/tcp/0"),
	)
	if err != nil {
		return nil, err
	}

	node := &Node{
		Host:      h,
		peers:     make(map[string]peer.AddrInfo),
		callbacks: callbacks,
	}

	// Set up stream handler
	h.SetStreamHandler(ProtocolID, node.handleIncomingStream)

	// Start mDNS discovery
	mdnsService := mdns.NewMdnsService(h, "p2p-file-share", &discoveryNotifee{node: node})
	if err := mdnsService.Start(); err != nil {
		return nil, err
	}
	node.mdnsService = mdnsService

	return node, nil
}

func (n *Node) handleIncomingStream(s network.Stream) {
	defer s.Close()
	
	// Read filename from stream
	filenameBuf := make([]byte, 256)
	bytesRead, err := s.Read(filenameBuf)
	if err != nil {
		return
	}
	filename := string(filenameBuf[:bytesRead])
	
	if n.callbacks.OnFileRequested != nil {
		n.callbacks.OnFileRequested(filename)
	}
	
	// Send the requested file
	n.SendFile(filename, s)
}

func (n *Node) SendFile(filename string, s network.Stream) error {
	file, err := os.Open(filename)
	if err != nil {
		if n.callbacks.OnFileSent != nil {
			n.callbacks.OnFileSent(filename, false)
		}
		return err
	}
	defer file.Close()

	_, err = io.Copy(s, file)
	success := err == nil
	
	if n.callbacks.OnFileSent != nil {
		n.callbacks.OnFileSent(filename, success)
	}
	
	return err
}

func (n *Node) SetAvailableFiles(files []string) {
	// This would be called by the API layer to set available files
}

func (n *Node) RequestAllFiles(peerID string) error {
	// For now, we'll let the API layer handle file sharing
	// when files are uploaded
	return nil
}

func (n *Node) RequestFile(peerID, filename string) error {
	pid, err := peer.Decode(peerID)
	if err != nil {
		return err
	}

	s, err := n.Host.NewStream(context.Background(), pid, ProtocolID)
	if err != nil {
		return err
	}
	defer s.Close()

	// Send filename request
	s.Write([]byte(filename))

	out, err := os.Create("received_" + filename)
	if err != nil {
		if n.callbacks.OnFileReceived != nil {
			n.callbacks.OnFileReceived(filename, false)
		}
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, s)
	success := err == nil
	
	if n.callbacks.OnFileReceived != nil {
		n.callbacks.OnFileReceived(filename, success)
	}
	
	return err
}

func (n *Node) ConnectToPeer(multiaddr string) error {
	addr, err := peer.AddrInfoFromString(multiaddr)
	if err != nil {
		return err
	}

	return n.Host.Connect(context.Background(), *addr)
}

func (n *Node) GetPeers() map[string]peer.AddrInfo {
	n.peersMutex.RLock()
	defer n.peersMutex.RUnlock()
	
	peers := make(map[string]peer.AddrInfo)
	for k, v := range n.peers {
		peers[k] = v
	}
	return peers
}

func (n *Node) GetInfo() (string, []string) {
	addrs := make([]string, len(n.Host.Addrs()))
	for i, addr := range n.Host.Addrs() {
		addrs[i] = addr.String()
	}
	return n.Host.ID().String(), addrs
}

func (n *Node) Close() error {
	if n.mdnsService != nil {
		n.mdnsService.Close()
	}
	return n.Host.Close()
}