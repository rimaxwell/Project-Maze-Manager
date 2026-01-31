package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"maze-generator/service"
)

func main() {
	fmt.Println("=== MAZE MANAGER TEST ===\n")

	// Create a maze manager
	manager := service.NewMazeManager(21, 21)

	width, height := manager.GetDimensions()
	startX, startY := manager.GetStartPosition()
	exitX, exitY := manager.GetExitPosition()

	fmt.Printf("Maze created: %dx%d\n", width, height)
	fmt.Printf("Start position: (%d, %d)\n", startX, startY)
	fmt.Printf("Exit position: (%d, %d)\n\n", exitX, exitY)

	// Print the initial maze
	printMazeWithPlayer(manager)

	fmt.Println("\nCommands: up, down, left, right, quit")
	fmt.Println("Type a command to move:\n")

	// Interactive command loop
	scanner := bufio.NewScanner(os.Stdin)
	moveCount := 0

	for scanner.Scan() {
		input := strings.TrimSpace(strings.ToLower(scanner.Text()))

		if input == "quit" {
			fmt.Println("Goodbye!")
			break
		}

		var direction service.MoveDirection
		switch input {
		case "up":
			direction = service.Up
		case "down":
			direction = service.Down
		case "left":
			direction = service.Left
		case "right":
			direction = service.Right
		default:
			fmt.Println("Invalid command. Use: up, down, left, right, or quit")
			continue
		}

		// Execute move
		response := manager.Move(direction)
		moveCount++

		fmt.Printf("\n--- Move %d ---\n", moveCount)
		if response.Success {
			fmt.Printf("✓ %s\n", response.Message)
		} else {
			fmt.Printf("✗ %s\n", response.Message)
		}

		// Print updated maze
		fmt.Println()
		printMazeWithPlayer(manager)

		// Check if reached exit
		if response.HasReachedExit {
			fmt.Printf("\n🎉 YOU REACHED THE EXIT IN %d MOVES! 🎉\n", moveCount)
			break
		}

		fmt.Println("\nEnter next command:")
	}
}

// printMazeWithPlayer prints the maze with the player's current position
func printMazeWithPlayer(manager *service.MazeManager) {
	maze := manager.GetMaze()
	playerX, playerY := manager.GetPlayerPosition()
	exitX, exitY := manager.GetExitPosition()

	height := len(maze)
	width := len(maze[0])

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if x == playerX && y == playerY {
				// Player position
				fmt.Print("P ")
			} else if x == exitX && y == exitY {
				// Exit position
				fmt.Print("E ")
			} else if maze[y][x] == 0 {
				// Wall
				fmt.Print("█ ")
			} else {
				// Passage
				fmt.Print("  ")
			}
		}
		fmt.Println()
	}
}
