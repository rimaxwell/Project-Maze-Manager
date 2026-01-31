package main

import (
	"flag"
	"fmt"
	"math/rand"
	"time"
)

func main() {
	width := flag.Int("width", 21, "Width of the maze (should be odd)")
	height := flag.Int("height", 21, "Height of the maze (should be odd)")
	flag.Parse()

	rand.Seed(time.Now().UnixNano())

	// Ensure dimensions are odd for proper maze generation
	if *width%2 == 0 {
		*width++
	}
	if *height%2 == 0 {
		*height++
	}

	maze := GenerateMaze(*width, *height)
	fmt.Println("=== GENERATED MAZE ===")
	PrintMaze(maze)

	fmt.Println("\n=== SOLVING MAZE (Starting from entrance at top) ===\n")
	// Entrance is at position (1, 0) - the opening in the top wall
	solution, allAttempts := SolveMaze(maze, 1, 0)
	PrintMazeWithSolution(maze, solution, allAttempts)

	fmt.Printf("\nFinal solution length: %d steps\n", len(solution))
	fmt.Printf("Total cells explored: %d cells\n", len(allAttempts))
}

// Maze represents a 2D grid where 0 is a wall and 1 is a passage
type Maze [][]int

// GenerateMaze creates a random maze using depth-first search
func GenerateMaze(width, height int) Maze {
	// Initialize maze with all walls
	maze := make(Maze, height)
	for i := range maze {
		maze[i] = make([]int, width)
	}

	// Start carving from position (1, 1)
	visited := make([][]bool, height)
	for i := range visited {
		visited[i] = make([]bool, width)
	}

	carvePath(maze, visited, 1, 1)

	// Ensure start and end are passages
	maze[0][1] = 1
	maze[height-1][width-2] = 1

	return maze
}

// carvePath recursively carves passages using depth-first search
func carvePath(maze Maze, visited [][]bool, x, y int) {
	visited[y][x] = true

	// Mark current cell as passage
	maze[y][x] = 1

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
		if nx < 1 || nx >= len(maze[0])-1 || ny < 1 || ny >= len(maze)-1 {
			continue
		}

		// Check if already visited
		if visited[ny][nx] {
			continue
		}

		// Carve passage between current and next cell
		maze[y+dir[1]/2][x+dir[0]/2] = 1

		carvePath(maze, visited, nx, ny)
	}
}

// PrintMaze prints the maze to console
func PrintMaze(maze Maze) {
	for _, row := range maze {
		for _, cell := range row {
			if cell == 0 {
				fmt.Print("█ ")
			} else {
				fmt.Print("  ")
			}
		}
		fmt.Println()
	}
}

// SolveMaze solves the maze using wall-following (right-hand rule)
// No knowledge of maze layout except the starting position
// Returns both the final solution path and all cells that were explored
func SolveMaze(maze Maze, startX, startY int) ([][2]int, [][2]int) {
	height := len(maze)
	width := len(maze[0])

	path := [][2]int{{startX, startY}}
	allAttempts := [][2]int{{startX, startY}}
	visited := make([][]bool, height)
	for i := range visited {
		visited[i] = make([]bool, width)
	}

	visited[startY][startX] = true
	currentX, currentY := startX, startY
	direction := 1 // 0=up, 1=right, 2=down, 3=left

	// Directions: up, right, down, left
	directionVectors := [][2]int{
		{0, -1},
		{1, 0},
		{0, 1},
		{-1, 0},
	}

	steps := 0
	maxSteps := height * width * 10 // Prevent infinite loops

	for steps < maxSteps {
		// Try to turn right and move (right-hand rule)
		turned := false
		for i := 0; i < 4; i++ {
			// Try right, then forward, then left, then back
			tryDir := (direction - 1 + i + 4) % 4
			dx := directionVectors[tryDir][0]
			dy := directionVectors[tryDir][1]
			nx, ny := currentX+dx, currentY+dy

			// Check bounds and if it's a passage
			if nx >= 0 && nx < width && ny >= 0 && ny < height && maze[ny][nx] == 1 {
				// Check if we've reached the exit (bottom wall opening)
				if ny == height-1 {
					path = append(path, [2]int{nx, ny})
					allAttempts = append(allAttempts, [2]int{nx, ny})
					return path, allAttempts
				}

				if !visited[ny][nx] {
					visited[ny][nx] = true
					path = append(path, [2]int{nx, ny})
					allAttempts = append(allAttempts, [2]int{nx, ny})
					currentX, currentY = nx, ny
					direction = tryDir
					turned = true
					break
				}
			}
		}

		if !turned {
			// Stuck, need to backtrack
			if len(path) > 1 {
				path = path[:len(path)-1]
				currentX, currentY = path[len(path)-1][0], path[len(path)-1][1]
			} else {
				break
			}
		}

		steps++
	}

	return path, allAttempts
}

// PrintMazeWithSolution prints the maze with the solution path and attempted paths marked
func PrintMazeWithSolution(maze Maze, solution [][2]int, allAttempts [][2]int) {
	height := len(maze)
	width := len(maze[0])

	// Create a map of final solution coordinates
	solutionMap := make(map[[2]int]bool)
	for _, pos := range solution {
		solutionMap[pos] = true
	}

	// Create a map of all attempted coordinates
	attemptMap := make(map[[2]int]bool)
	for _, pos := range allAttempts {
		attemptMap[pos] = true
	}

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if solutionMap[[2]int{x, y}] {
				// Mark final solution path with ✓
				fmt.Print("✓ ")
			} else if attemptMap[[2]int{x, y}] {
				// Mark attempted but dead-end paths with ×
				fmt.Print("× ")
			} else if maze[y][x] == 0 {
				fmt.Print("█ ")
			} else {
				fmt.Print("  ")
			}
		}
		fmt.Println()
	}
}
