package service

import (
	"fmt"
	"math/rand"
)

// Maze represents a 2D grid where 0 is a wall and 1 is a passage
type Maze [][]int

// MazeManager manages maze creation and navigation
type MazeManager struct {
	maze      Maze
	playerX   int
	playerY   int
	startX    int
	startY    int
	width     int
	height    int
	exitX     int
	exitY     int
	hasReachedExit bool
}

// NewMazeManager creates a new MazeManager instance
func NewMazeManager(width, height int) *MazeManager {
	// Ensure dimensions are odd
	if width%2 == 0 {
		width++
	}
	if height%2 == 0 {
		height++
	}

	mm := &MazeManager{
		width:  width,
		height: height,
		startX: 1,
		startY: 0,
		exitX:  width - 2,
		exitY:  height - 1,
	}

	mm.GenerateMaze()
	return mm
}

// GenerateMaze creates a random maze using depth-first search
func (mm *MazeManager) GenerateMaze() {
	// Initialize maze with all walls
	mm.maze = make(Maze, mm.height)
	for i := range mm.maze {
		mm.maze[i] = make([]int, mm.width)
	}

	// Start carving from position (1, 1)
	visited := make([][]bool, mm.height)
	for i := range visited {
		visited[i] = make([]bool, mm.width)
	}

	mm.carvePath(visited, 1, 1)

	// Ensure start and end are passages
	mm.maze[0][mm.startX] = 1
	mm.maze[mm.exitY][mm.exitX] = 1

	// Initialize player position at start
	mm.playerX = mm.startX
	mm.playerY = mm.startY
	mm.hasReachedExit = false
}

// carvePath recursively carves passages using depth-first search
func (mm *MazeManager) carvePath(visited [][]bool, x, y int) {
	visited[y][x] = true
	mm.maze[y][x] = 1

	// Directions: up, right, down, left
	directions := [][2]int{
		{0, -2},
		{2, 0},
		{0, 2},
		{-2, 0},
	}

	// Shuffle directions for randomness
	rand.Shuffle(len(directions), func(i, j int) {
		directions[i], directions[j] = directions[j], directions[i]
	})

	for _, dir := range directions {
		nx := x + dir[0]
		ny := y + dir[1]

		// Check bounds
		if nx < 1 || nx >= mm.width-1 || ny < 1 || ny >= mm.height-1 {
			continue
		}

		// Check if already visited
		if visited[ny][nx] {
			continue
		}

		// Carve passage between current and next cell
		mm.maze[y+dir[1]/2][x+dir[0]/2] = 1

		mm.carvePath(visited, nx, ny)
	}
}

// MoveDirection represents a direction for movement
type MoveDirection string

const (
	Up    MoveDirection = "up"
	Down  MoveDirection = "down"
	Left  MoveDirection = "left"
	Right MoveDirection = "right"
)

// MoveResponse represents the response to a move command
type MoveResponse struct {
	Success        bool
	NewX           int
	NewY           int
	Message        string
	HasReachedExit bool
	WallUp         bool
	WallRight      bool
	WallDown       bool
	WallLeft       bool
}

// Move attempts to move the player in the specified direction
func (mm *MazeManager) Move(direction MoveDirection) MoveResponse {
	var newX, newY int

	switch direction {
	case Up:
		newX, newY = mm.playerX, mm.playerY-1
	case Down:
		newX, newY = mm.playerX, mm.playerY+1
	case Left:
		newX, newY = mm.playerX-1, mm.playerY
	case Right:
		newX, newY = mm.playerX+1, mm.playerY
	default:
		return MoveResponse{
			Success: false,
			NewX:    mm.playerX,
			NewY:    mm.playerY,
			Message: "Invalid direction",
		}
	}

	// Check bounds
	if newX < 0 || newX >= mm.width || newY < 0 || newY >= mm.height {
		// Get walls around current position
		wallUp, wallRight, wallDown, wallLeft := mm.GetWallsAroundPosition(mm.playerX, mm.playerY)
		return MoveResponse{
			Success:   false,
			NewX:      mm.playerX,
			NewY:      mm.playerY,
			Message:   "Cannot move outside maze bounds",
			WallUp:    wallUp,
			WallRight: wallRight,
			WallDown:  wallDown,
			WallLeft:  wallLeft,
		}
	}

	// Check if it's a passage (not a wall)
	if mm.maze[newY][newX] == 0 {
		// Get walls around current position
		wallUp, wallRight, wallDown, wallLeft := mm.GetWallsAroundPosition(mm.playerX, mm.playerY)
		return MoveResponse{
			Success:   false,
			NewX:      mm.playerX,
			NewY:      mm.playerY,
			Message:   "Cannot move into a wall",
			WallUp:    wallUp,
			WallRight: wallRight,
			WallDown:  wallDown,
			WallLeft:  wallLeft,
		}
	}

	// Move is valid
	mm.playerX = newX
	mm.playerY = newY

	// Check if reached exit
	if mm.playerX == mm.exitX && mm.playerY == mm.exitY {
		mm.hasReachedExit = true
	}

	// Get walls around new position
	wallUp, wallRight, wallDown, wallLeft := mm.GetWallsAroundPosition(mm.playerX, mm.playerY)

	return MoveResponse{
		Success:        true,
		NewX:           mm.playerX,
		NewY:           mm.playerY,
		Message:        fmt.Sprintf("Moved %s to (%d, %d)", direction, mm.playerX, mm.playerY),
		HasReachedExit: mm.hasReachedExit,
		WallUp:         wallUp,
		WallRight:      wallRight,
		WallDown:       wallDown,
		WallLeft:       wallLeft,
	}
}

// GetMaze returns the current maze
func (mm *MazeManager) GetMaze() Maze {
	return mm.maze
}

// GetPlayerPosition returns the current player position
func (mm *MazeManager) GetPlayerPosition() (int, int) {
	return mm.playerX, mm.playerY
}

// GetWallsAroundPosition returns which walls exist in all 4 directions from a position
func (mm *MazeManager) GetWallsAroundPosition(x, y int) (up, right, down, left bool) {
	// Check up
	if y-1 < 0 {
		up = true
	} else if mm.maze[y-1][x] == 0 {
		up = true
	}
	// Check right
	if x+1 >= mm.width {
		right = true
	} else if mm.maze[y][x+1] == 0 {
		right = true
	}
	// Check down
	if y+1 >= mm.height {
		down = true
	} else if mm.maze[y+1][x] == 0 {
		down = true
	}
	// Check left
	if x-1 < 0 {
		left = true
	} else if mm.maze[y][x-1] == 0 {
		left = true
	}
	return
}

// GetDimensions returns the maze dimensions
func (mm *MazeManager) GetDimensions() (int, int) {
	return mm.width, mm.height
}

// GetStartPosition returns the starting position
func (mm *MazeManager) GetStartPosition() (int, int) {
	return mm.startX, mm.startY
}

// GetExitPosition returns the exit position
func (mm *MazeManager) GetExitPosition() (int, int) {
	return mm.exitX, mm.exitY
}

// HasReachedExit returns whether the player has reached the exit
func (mm *MazeManager) HasReachedExit() bool {
	return mm.hasReachedExit
}
