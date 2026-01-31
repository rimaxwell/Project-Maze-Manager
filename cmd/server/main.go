package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sync"

	"maze-generator/service"
)

// MazeServer handles maze API requests
type MazeServer struct {
	managers map[string]*service.MazeManager
	mu       sync.Mutex
	port     int
}

// NewMazeServer creates a new maze server
func NewMazeServer(port int) *MazeServer {
	return &MazeServer{
		managers: make(map[string]*service.MazeManager),
		port:     port,
	}
}

// API Response types
type CreateMazeRequest struct {
	Width  int `json:"width,omitempty"`
	Height int `json:"height,omitempty"`
}

type CreateMazeResponse struct {
	MazeID string `json:"maze_id"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
	StartX int    `json:"start_x"`
	StartY int    `json:"start_y"`
	ExitX  int    `json:"exit_x"`
	ExitY  int    `json:"exit_y"`
	Message string `json:"message"`
}

type MoveRequest struct {
	Direction string `json:"direction"`
}

type MoveResponse struct {
	Success        bool   `json:"success"`
	Message        string `json:"message"`
	PlayerX        int    `json:"player_x"`
	PlayerY        int    `json:"player_y"`
	HasReachedExit bool   `json:"has_reached_exit"`
	WallUp         bool   `json:"wall_up"`
	WallRight      bool   `json:"wall_right"`
	WallDown       bool   `json:"wall_down"`
	WallLeft       bool   `json:"wall_left"`
}

// HTTP Handlers

// POST /maze - Create a new maze
func (ms *MazeServer) createMaze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateMazeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	// Default dimensions
	width := req.Width
	height := req.Height
	if width == 0 {
		width = 21
	}
	if height == 0 {
		height = 21
	}

	// Generate unique maze ID
	mazeID := fmt.Sprintf("maze_%d", len(ms.managers)+1)

	ms.mu.Lock()
	manager := service.NewMazeManager(width, height)
	ms.managers[mazeID] = manager
	ms.mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)

	w.Header().Set("X-Maze-ID", mazeID)
	startX, startY := manager.GetStartPosition()
	exitX, exitY := manager.GetExitPosition()

	json.NewEncoder(w).Encode(CreateMazeResponse{
		MazeID:  mazeID,
		Width:   width,
		Height:  height,
		StartX:  startX,
		StartY:  startY,
		ExitX:   exitX,
		ExitY:   exitY,
		Message: "Maze created successfully",
	})
}

// POST /maze/{mazeID}/move - Move in the maze
func (ms *MazeServer) move(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	mazeID := r.URL.Query().Get("id")
	if mazeID == "" {
		http.Error(w, "Missing maze id parameter", http.StatusBadRequest)
		return
	}

	var req MoveRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	ms.mu.Lock()
	manager, exists := ms.managers[mazeID]
	ms.mu.Unlock()

	if !exists {
		http.Error(w, "Maze not found", http.StatusNotFound)
		return
	}

	// Convert string to direction
	direction := service.MoveDirection(req.Direction)
	result := manager.Move(direction)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(MoveResponse{
		Success:        result.Success,
		Message:        result.Message,
		PlayerX:        result.NewX,
		PlayerY:        result.NewY,
		HasReachedExit: result.HasReachedExit,
		WallUp:         result.WallUp,
		WallRight:      result.WallRight,
		WallDown:       result.WallDown,
		WallLeft:       result.WallLeft,
	})
}

// POST /maze/{mazeID}/reset - Reset the maze
func (ms *MazeServer) resetMaze(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	mazeID := r.URL.Query().Get("id")
	if mazeID == "" {
		http.Error(w, "Missing maze id parameter", http.StatusBadRequest)
		return
	}

	ms.mu.Lock()
	manager, exists := ms.managers[mazeID]
	ms.mu.Unlock()

	if !exists {
		http.Error(w, "Maze not found", http.StatusNotFound)
		return
	}

	manager.GenerateMaze()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Maze reset successfully",
	})
}

// GET /health - Health check
func (ms *MazeServer) health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"service": "maze-manager",
	})
}

// Start starts the HTTP server
func (ms *MazeServer) Start() {
	http.HandleFunc("/health", ms.health)
	http.HandleFunc("/maze", ms.createMaze)
	http.HandleFunc("/maze/move", ms.move)
	http.HandleFunc("/maze/reset", ms.resetMaze)

	addr := fmt.Sprintf("127.0.0.1:%d", ms.port)
	log.Printf("Maze Manager API Server starting on http://127.0.0.1:%d\n", ms.port)
	log.Printf("POST   /maze           - Create a new maze\n")
	log.Printf("POST   /maze/move      - Move in the maze (blind navigation)\n")
	log.Printf("POST   /maze/reset     - Reset the maze\n")
	log.Printf("GET    /health         - Health check\n")

	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}

func main() {
	server := NewMazeServer(8080)
	server.Start()
}
