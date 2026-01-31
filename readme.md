# Project Maze Manager

A Go-based REST API service for generating random mazes and solving them using blind navigation with wall-following algorithm.

## Features

- **Random Maze Generation**: Creates perfect mazes using depth-first search with recursive backtracking
- **Blind Navigation**: Maze solver operates without knowledge of the full maze layout
- **Wall-Following Algorithm**: Uses right-hand rule to navigate through mazes automatically
- **REST API**: HTTP-based API for maze operations
- **Path Tracking**: Visualizes solution paths (✓), dead-ends (×), discovered walls (█), start (S), and exit (E)

## Project Structure

```
.
├── cmd/
│   ├── client/          # HTTP client that solves mazes
│   │   └── main.go
│   ├── server/          # REST API server
│   │   └── main.go
│   └── test/            # Original interactive test (deprecated)
│       └── main.go
├── service/             # Maze management library
│   └── maze_manager.go
├── main.go              # Original standalone maze generator
├── go.mod               # Go module definition
├── README.md            # This file
├── .gitignore           # Git ignore rules
└── [executables]        # Compiled binaries
    ├── server.exe
    ├── client.exe
    ├── maze-generator.exe
    └── test.exe
```

## Building

### Requirements
- Go 1.21+
- Windows (or modify for your OS)

### Build Commands

```powershell
# Build server
go build -o server.exe ./cmd/server

# Build client
go build -o client.exe ./cmd/client

# Build original standalone solver
go build -o maze-generator.exe ./main.go
```

## Running

### Start the Server
```powershell
.\server.exe
```
Server listens on `http://127.0.0.1:8080`

### Run the Client (in another terminal)
```powershell
.\client.exe
```

The client will:
1. Create a new 21×21 maze
2. Automatically solve it using wall-following algorithm
3. Display the discovered maze layout with:
   - `S` = Start position
   - `E` = Discovered exit position
   - `P` = Player current position
   - `✓` = Solution path cells
   - `×` = Dead-end explored cells
   - `█` = Discovered walls
   - Spaces = Discovered passages

## API Endpoints

### POST /maze
Create a new maze

**Request:**
```json
{
  "width": 21,
  "height": 21
}
```

**Response:**
```json
{
  "maze_id": "maze_1",
  "width": 21,
  "height": 21,
  "start_x": 1,
  "start_y": 0,
  "exit_x": 19,
  "exit_y": 20,
  "message": "Maze created successfully"
}
```

### POST /maze/move
Execute a move in the maze (blind navigation - only returns success/exit status)

**Request:**
```json
{
  "direction": "up"
}
```

**Response:**
```json
{
  "success": true,
  "message": "Moved up",
  "player_x": 1,
  "player_y": 1,
  "has_reached_exit": false
}
```

Valid directions: `up`, `down`, `left`, `right`

### POST /maze/reset
Reset the current maze

### GET /health
Health check endpoint

## Algorithm Details

### Maze Generation
- Uses Depth-First Search (DFS) with recursive backtracking
- Creates perfect mazes (exactly one path between any two points)
- Ensures odd dimensions (automatically increments even values)

### Maze Solving
- Wall-following (right-hand rule) algorithm
- Blind navigation: no prior knowledge of maze layout except entrance
- Preference order for movement: right → forward → left → back
- Tracks visited cells to detect and mark dead-ends

## Example Output

```
  S █ █ █ █
  ✓ ✓ ✓ ✓ ✓ █ × × × × × × ×   × × × × ×
          ✓ █ × █ █ █ █ █ ×   × █ █ █ ×
          ✓ █ × █ × × × █ × × × █ × × ×
          ✓ █ × █ ×   × █ █ █ █ █ ×
  ✓ ✓ ✓   ✓ █ × █ ×   × × × × × █ × × ×
  ✓ █ ✓   ✓ █ × █ ×       █ █ █   █ █ ×
  ✓ █ ✓ ✓ ✓ █ × █ × × × █ ✓ ✓ ✓ █ ✓ ✓ ✓
  ✓ █ █ █ █   × █ █ █ × █ ✓   ✓ █ ✓   ✓ █
  ✓ █ × × ×   × × × × × █ ✓   ✓ █ ✓   ✓ █
  ✓ █ █ █ ×       × █ █ █ ✓   ✓ █ ✓   ✓ █
  ✓ ✓ ✓ █ ×   × × × █ ✓ ✓ ✓   ✓ ✓ ✓   ✓ █
      ✓ █ ×   × █ █ █ ✓               ✓ █
      ✓ █ × × × █ ✓ ✓ ✓               ✓ █ 
      ✓ █ █ █ █ █ ✓                   ✓ █
      ✓ ✓ ✓ ✓ ✓ █ ✓ ✓ ✓           ✓ ✓ ✓ █
              ✓ █ × █ ✓           ✓ █ █
          ✓ ✓ ✓ █ × █ ✓           ✓ █ × █
          ✓ █ █ █ █ █ ✓           ✓ █ ×
          ✓ ✓ ✓ ✓ ✓ ✓ ✓           ✓ ✓ ✓
                                      P
```

Showing: 238 total moves, 95-step solution path, 72 dead-end cells explored

## License

MIT

You can modify the algorithm by:
- Changing the initial dimensions
- Modifying direction vectors in `carvePath`
- Implementing different randomization strategies
- Adding file output capabilities
