package api

import (
	"io"
	"net/http"
	"os"
	"p2p-file-share/pkg/p2p"

	"github.com/gin-gonic/gin"
)

type Server struct {
	node *p2p.Node
	availableFiles []string
	notifications []string
}

func NewServer(node *p2p.Node) *Server {
	return &Server{node: node, notifications: make([]string, 0)}
}

func (s *Server) AddNotification(msg string) {
	s.notifications = append(s.notifications, msg)
	// Keep only last 10 notifications
	if len(s.notifications) > 10 {
		s.notifications = s.notifications[1:]
	}
}

func (s *Server) getNotifications(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"notifications": s.notifications})
}

func (s *Server) SetupRoutes() *gin.Engine {
	r := gin.Default()
	
	// Serve static files
	r.Static("/static", "./")
	r.GET("/", func(c *gin.Context) {
		c.File("./frontend-example.html")
	})
	
	// Enable CORS
	r.Use(func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		
		if c.Request.Method == "OPTIONS" {
			c.AbortWithStatus(204)
			return
		}
		
		c.Next()
	})

	api := r.Group("/api/v1")
	{
		api.GET("/node/info", s.getNodeInfo)
		api.GET("/peers", s.getPeers)
		api.GET("/notifications", s.getNotifications)
		api.POST("/connect", s.connectToPeer)
		api.POST("/request-file", s.requestFile)
		api.POST("/send-file", s.sendFile)
		api.POST("/send-to-peer", s.sendToPeer)
	}

	return r
}

func (s *Server) getNodeInfo(c *gin.Context) {
	id, addrs := s.node.GetInfo()
	c.JSON(http.StatusOK, gin.H{
		"peer_id": id,
		"addresses": addrs,
	})
}

func (s *Server) getPeers(c *gin.Context) {
	peers := s.node.GetPeers()
	peerList := make([]gin.H, 0, len(peers))
	
	for id, info := range peers {
		addrs := make([]string, len(info.Addrs))
		for i, addr := range info.Addrs {
			addrs[i] = addr.String()
		}
		peerList = append(peerList, gin.H{
			"peer_id": id,
			"addresses": addrs,
		})
	}
	
	c.JSON(http.StatusOK, gin.H{"peers": peerList})
}

func (s *Server) connectToPeer(c *gin.Context) {
	var req struct {
		Multiaddr string `json:"multiaddr" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	if err := s.node.ConnectToPeer(req.Multiaddr); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	
	c.JSON(http.StatusOK, gin.H{"message": "Connected successfully"})
}

func (s *Server) requestFile(c *gin.Context) {
	var req struct {
		PeerID   string `json:"peer_id" binding:"required"`
		Filename string `json:"filename" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	go func() {
		s.node.RequestFile(req.PeerID, req.Filename)
	}()
	
	c.JSON(http.StatusOK, gin.H{"message": "File request initiated"})
}

func (s *Server) sendFile(c *gin.Context) {
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "No file uploaded"})
		return
	}
	defer file.Close()

	// Save uploaded file
	out, err := os.Create(header.Filename)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
		return
	}
	defer out.Close()

	io.Copy(out, file)
	
	// Add to available files list
	s.availableFiles = append(s.availableFiles, header.Filename)
	s.node.AddAvailableFile(header.Filename)
	
	// Share with all connected peers
	peers := s.node.GetPeers()
	for peerID := range peers {
		go s.node.RequestFile(peerID, header.Filename)
	}
	
	s.AddNotification("File uploaded: " + header.Filename)
	c.JSON(http.StatusOK, gin.H{"message": "File uploaded and shared", "filename": header.Filename})
}

func (s *Server) sendToPeer(c *gin.Context) {
	var req struct {
		PeerID   string `json:"peer_id" binding:"required"`
		Filename string `json:"filename" binding:"required"`
	}
	
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	
	// Send file to specific peer
	go s.node.RequestFile(req.PeerID, req.Filename)
	
	s.AddNotification("Sending " + req.Filename + " to peer: " + req.PeerID[:12] + "...")
	c.JSON(http.StatusOK, gin.H{"message": "File sent to specific peer"})
}