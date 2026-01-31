package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// API Request/Response types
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

// API Client
type MazeClient struct {
	baseURL string
	client  *http.Client
	mazeID  string
}

// NewMazeClient creates a new maze API client
func NewMazeClient(baseURL string) *MazeClient {
	return &MazeClient{
		baseURL: baseURL,
		client:  &http.Client{},
		mazeID:  "",
	}
}

// CreateMaze creates a new maze
func (mc *MazeClient) CreateMaze(width, height int) (*CreateMazeResponse, error) {
	req := CreateMazeRequest{
		Width:  width,
		Height: height,
	}

	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", mc.baseURL+"/maze", bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := mc.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to create maze: %s", string(bodyBytes))
	}

	var result CreateMazeResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	mc.mazeID = result.MazeID
	return &result, nil
}

// Move moves in the maze
func (mc *MazeClient) Move(direction string) (*MoveResponse, error) {
	if mc.mazeID == "" {
		return nil, fmt.Errorf("no maze created yet")
	}

	req := MoveRequest{Direction: direction}
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequest("POST", mc.baseURL+"/maze/move?id="+mc.mazeID, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := mc.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("failed to move: %s", string(bodyBytes))
	}

	var result MoveResponse
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	return &result, nil
}

// ResetMaze resets the maze
func (mc *MazeClient) ResetMaze() error {
	if mc.mazeID == "" {
		return fmt.Errorf("no maze created yet")
	}

	resp, err := mc.client.Post(mc.baseURL+"/maze/reset?id="+mc.mazeID, "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		bodyBytes, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("failed to reset maze: %s", string(bodyBytes))
	}

	return nil
}

func main() {
	fmt.Println("=== MAZE MANAGER API CLIENT - BLIND AUTO SOLVER ===\n")

	// Connect to API server
	client := NewMazeClient("http://127.0.0.1:8080")

	fmt.Println("Creating a new maze...")
	mazeResp, err := client.CreateMaze(21, 21)
	if err != nil {
		fmt.Printf("Error creating maze: %v\n", err)
		os.Exit(1)
	}

	fmt.Printf("✓ %s\n", mazeResp.Message)
	fmt.Printf("  Maze ID: %s\n", mazeResp.MazeID)
	fmt.Printf("  Dimensions: %dx%d\n", mazeResp.Width, mazeResp.Height)
	fmt.Printf("  Start: (%d, %d)\n", mazeResp.StartX, mazeResp.StartY)
	fmt.Printf("  Exit: (%d, %d) [UNKNOWN - blind navigation]\n\n", mazeResp.ExitX, mazeResp.ExitY)

	// Track discovered maze layout (walls and passages)
	// 0 = unknown, 1 = passage, 2 = wall
	discoveredMaze := make([][]int, mazeResp.Height)
	for i := range discoveredMaze {
		discoveredMaze[i] = make([]int, mazeResp.Width)
	}

	// Track visited cells, solution path, and dead-end branch
	visitedCells := make(map[[2]int]bool)
	solutionPath := make(map[[2]int]bool)
	deadEnds := make(map[[2]int]bool)
	immediateDeadEnds := make(map[[2]int]bool) // Track the immediate dead-end cell (turn-back point)
	pathStack := [][2]int{} // Stack to track the current path for backtracking

	currentX := mazeResp.StartX
	currentY := mazeResp.StartY

	// Mark starting position as visited and as a passage
	visitedCells[[2]int{currentX, currentY}] = true
	solutionPath[[2]int{currentX, currentY}] = true
	pathStack = append(pathStack, [2]int{currentX, currentY})
	discoveredMaze[currentY][currentX] = 1
	lastValidPosition := [2]int{currentX, currentY}

	fmt.Println("=== SOLVING MAZE (using wall-following algorithm - BLIND) ===")
	fmt.Printf("Starting at (%d, %d), exit location unknown\n\n", currentX, currentY)

	// Store start and exit positions for display
	startX := mazeResp.StartX
	startY := mazeResp.StartY
	discoveredExit := [2]int{-1, -1} // Will be set when exit is reached

	// Auto-solve using wall-following (right-hand rule)
	moveCount := 0
	direction := 1 // 0=up, 1=right, 2=down, 3=left
	directions := []string{"up", "right", "down", "left"}
	directionVectors := [][2]int{{0, -1}, {1, 0}, {0, 1}, {-1, 0}}

	maxMoves := mazeResp.Width * mazeResp.Height * 10 // Prevent infinite loops

	for moveCount < maxMoves {
		// Try to move in wall-following order
		moved := false
		for i := 0; i < 4; i++ {
			// Try right, then forward, then left, then back
			tryDir := (direction - 1 + i + 4) % 4
			dirStr := directions[tryDir]

			// Execute move
			moveResp, err := client.Move(dirStr)
			if err != nil {
				continue
			}

			if moveResp.Success {
				moveCount++
				newPos := [2]int{moveResp.PlayerX, moveResp.PlayerY}
				currentX = moveResp.PlayerX
				currentY = moveResp.PlayerY

				// Mark this cell as a passage (we reached it)
				discoveredMaze[currentY][currentX] = 1

				// Record walls around us from server response (360-degree scan)
				// Each direction: 0=up, 1=right, 2=down, 3=left
				wallInfo := []bool{moveResp.WallUp, moveResp.WallRight, moveResp.WallDown, moveResp.WallLeft}
				for wallDir := 0; wallDir < 4; wallDir++ {
					if wallInfo[wallDir] {
						vec := directionVectors[wallDir]
						wallX := currentX + vec[0]
						wallY := currentY + vec[1]
						if wallX >= 0 && wallX < mazeResp.Width && wallY >= 0 && wallY < mazeResp.Height {
							if discoveredMaze[wallY][wallX] != 1 { // Don't overwrite known passages
								discoveredMaze[wallY][wallX] = 2
							}
						}
					}
				}

				// Track visited cells and solution path
				if !visitedCells[newPos] {
					// New cell visited - part of the solution (for now)
					visitedCells[newPos] = true
					solutionPath[newPos] = true
					pathStack = append(pathStack, newPos)
					lastValidPosition = newPos
				} else {
					// We hit a cell we've already visited - this is a dead-end branch
					// Mark the cell we came from (the turn-back point) as immediate dead-end
					immediateDeadEnds[lastValidPosition] = true
					
					// Mark all cells in the current branch from last visited to here as dead-ends
					for len(pathStack) > 0 {
						stackTop := pathStack[len(pathStack)-1]
						pathStack = pathStack[:len(pathStack)-1]
						if stackTop == newPos {
							// Found where we came from, stop backtracking
							break
						}
						deadEnds[stackTop] = true
						delete(solutionPath, stackTop)
					}
					// Add the revisited cell back to path (it's not a dead-end, it's a branch point)
					if len(pathStack) > 0 && pathStack[len(pathStack)-1] != newPos {
						pathStack = append(pathStack, newPos)
					}
				}

				direction = tryDir
				moved = true

				// Check if reached exit
				if moveResp.HasReachedExit {
					discoveredExit = [2]int{currentX, currentY}
					fmt.Printf("\n🎉 EXIT REACHED! 🎉\n")
					fmt.Printf("Total moves: %d\n", moveCount)
					fmt.Printf("Solution path length: %d steps\n", len(solutionPath))
					fmt.Printf("Dead ends explored: %d cells\n", len(deadEnds))

				fmt.Println("\n=== SOLVED MAZE (discovered layout) ===\n")
				printDiscoveredMaze(discoveredMaze, mazeResp.Width, mazeResp.Height, currentX, currentY, startX, startY, discoveredExit, solutionPath, deadEnds, immediateDeadEnds)
					return
				}

				break
			} else {
				// Move failed - but we still get wall info from current position
				if moveResp != nil {
					wallInfo := []bool{moveResp.WallUp, moveResp.WallRight, moveResp.WallDown, moveResp.WallLeft}
					for wallDir := 0; wallDir < 4; wallDir++ {
						if wallInfo[wallDir] {
							vec := directionVectors[wallDir]
							wallX := currentX + vec[0]
							wallY := currentY + vec[1]
							if wallX >= 0 && wallX < mazeResp.Width && wallY >= 0 && wallY < mazeResp.Height {
								if discoveredMaze[wallY][wallX] != 1 { // Don't overwrite known passages
									discoveredMaze[wallY][wallX] = 2
								}
							}
						}
					}
				}
			}
		}

		if !moved {
			// Stuck, need to backtrack
			fmt.Printf("Backtracking from (%d, %d)...\n", lastValidPosition[0], lastValidPosition[1])
			break
		}
	}

	if moveCount >= maxMoves {
		fmt.Printf("Max moves exceeded (%d). Maze may be unsolvable or very complex.\n", maxMoves)
	}

	fmt.Println("\n=== FINAL DISCOVERED MAZE ===\n")
	printDiscoveredMaze(discoveredMaze, mazeResp.Width, mazeResp.Height, currentX, currentY, startX, startY, discoveredExit, solutionPath, deadEnds, immediateDeadEnds)
}

// printDiscoveredMaze prints the maze with only discovered layout (walls found and passages explored)
func printDiscoveredMaze(maze [][]int, width, height, playerX, playerY, startX, startY int, discoveredExit [2]int, solutionPath map[[2]int]bool, deadEnds map[[2]int]bool, immediateDeadEnds map[[2]int]bool) {
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			// Check markers first (highest priority)
			if x == playerX && y == playerY {
				fmt.Print("P ")
			} else if x == startX && y == startY {
				fmt.Print("S ")
			} else if discoveredExit[0] != -1 && x == discoveredExit[0] && y == discoveredExit[1] {
				fmt.Print("E ")
			} else if immediateDeadEnds[[2]int{x, y}] {
				// Immediate dead-end (turn-back point) - lowercase x
				fmt.Print("x ")
			} else if solutionPath[[2]int{x, y}] {
				// Part of solution path
				fmt.Print("✓ ")
			} else if deadEnds[[2]int{x, y}] {
				// Dead end that was explored - asterisk
				fmt.Print("* ")
			} else if maze[y][x] == 2 {
				// Discovered wall
				fmt.Print("█ ")
			} else if maze[y][x] == 1 {
				// Discovered passage but not part of solution
				fmt.Print("  ")
			} else {
				// Unknown area (not yet discovered) - display as space
				fmt.Print("  ")
			}
		}
		fmt.Println()
	}
}
