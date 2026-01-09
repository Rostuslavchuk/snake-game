# Snake Game

A classic Snake game implementation built with Go and Ebiten, featuring smooth gameplay, collision detection, and a modern take on the timeless arcade classic.

## 🎯 Overview

This project recreates the iconic Snake game with modern development practices:
- **Classic Gameplay**: Traditional snake mechanics with smooth controls
- **Collision Detection**: Self-collision and boundary detection
- **Score System**: Real-time score tracking based on food consumption
- **Game States**: Active gameplay and game over screens
- **Responsive Controls**: Smooth directional movement with prevention of reverse moves

## 🛠️ Technology Stack

- **Language**: Go 1.21+
- **Game Engine**: [Ebiten v2](https://github.com/hajimehoshi/ebiten) - A dead simple 2D game engine for Go
- **Graphics**: Vector-based rendering for clean visuals
- **Text Rendering**: Built-in font system for UI elements
- **Math**: Random number generation for food placement

## 🚀 Features

### Core Gameplay
- **Snake Movement**: Smooth grid-based movement in four directions
- **Food System**: Randomly placed food items with collision detection
- **Growth Mechanic**: Snake grows when consuming food
- **Score Tracking**: Points awarded for each food item consumed
- **Game Over**: Self-collision detection with restart functionality
- **Wrap-around**: Snake wraps around screen edges for continuous play

### Visual Features
- **Clean Graphics**: Minimalist vector-based rendering
- **Color Coding**: Green snake, red food, white text
- **Game Over Screen**: Clear end-game display with score and restart prompt
- **Real-time Score**: Live score display during gameplay

### Game Mechanics
- **Grid System**: 20x20 grid for precise movement
- **Frame Rate**: 15 TPS (ticks per second) for classic snake speed
- **Collision Detection**: Accurate self-collision and food detection
- **Direction Lock**: Prevents 180-degree turns to avoid immediate self-collision

## 📋 Prerequisites

- Go 1.21 or higher installed
- Git for cloning the repository

## 🛠️ Installation

1. **Clone the repository**
   ```bash
   git clone <repository-url>
   cd snake
   ```

2. **Install dependencies**
   ```bash
   go mod tidy
   ```

## 🎮 Usage

### Running the Game

```bash
go run main.go
```

### Controls

| Key | Action |
|-----|--------|
| **↑** | Move up |
| **↓** | Move down |
| **←** | Move left |
| **→** | Move right |
| **Enter** | Restart game (when game over) |
| **ESC** | Exit game |

### Gameplay

1. **Starting**: Game begins automatically with a 5-segment snake
2. **Movement**: Use arrow keys to control the snake's direction
3. **Eating**: Guide the snake to consume red food items
4. **Growing**: Snake grows by one segment for each food item consumed
5. **Scoring**: Each food item adds 1 point to your score
6. **Game Over**: Game ends when the snake collides with itself
7. **Restart**: Press Enter to start a new game after game over

## 🏗️ Project Structure

```
snake/
├── main.go              # Main game loop and logic
├── go.mod               # Go module file
├── go.sum               # Go module checksums
└── README.md            # This file
```

## 🧩 Core Components

### Game Structure
```go
type Game struct {
    snake         []Position
    startPosition Position
    direction     Directions
    tailSize      int
    gameOver      bool
    snakeColor    color.RGBA
    foodColor     color.RGBA
    foodPosition  Position
}

type Position struct {
    X, Y int
}

type Directions struct {
    X, Y int
}
```

### Key Systems

1. **Movement System**
   - Grid-based movement with direction vectors
   - Wrap-around boundary handling
   - Direction locking to prevent reverse moves

2. **Collision Detection**
   - Self-collision detection for game over state
   - Food collision for growth and scoring
   - Boundary wrapping for continuous play area

3. **Food Generation**
   - Random placement avoiding snake body
   - Immediate respawn after consumption
   - Collision-free positioning algorithm

4. **Rendering System**
   - Vector-based rectangle rendering
   - Text overlay for score and game over
   - Clean, minimalist visual design

## 🔧 Configuration

### Game Constants
```go
const (
    screenW = 400        // Screen width in pixels
    screenH = 400        // Screen height in pixels
    cellS   = 20         // Cell size in pixels
)
```

### Color Scheme
```go
snakeColor = color.RGBA{R: 0, G: 255, B: 0, A: 255}  // Green
foodColor  = color.RGBA{R: 255, G: 0, B: 0, A: 255}  // Red
textColors = color.White                              // White text
```

## 🎯 Performance Considerations

- **Optimized Rendering**: Efficient vector drawing with minimal overhead
- **Memory Management**: Fixed-size arrays prevent memory leaks
- **Frame Rate Control**: Consistent 15 TPS for predictable gameplay
- **Collision Detection**: Efficient array-based collision checking

## 🧪 Game Mechanics Details

### Movement Algorithm
1. Update snake head position based on current direction
2. Check for boundary collisions and wrap around if necessary
3. Detect self-collision for game over condition
4. Add new head position to snake body
5. Remove tail segment if no food was consumed
6. Check for food collision and handle growth

### Food Generation
1. Generate random coordinates within grid bounds
2. Check if position conflicts with snake body
3. Regenerate if collision detected
4. Place food at valid position

### Score System
- **Base Score**: 0 points at game start
- **Points per Food**: 1 point
- **Score Display**: Real-time updates during gameplay
- **Final Score**: Displayed on game over screen

## 🚧 Development Notes

### Extending the Game
- Add difficulty levels with speed variations
- Implement different food types with varying point values
- Add power-ups (speed boost, invincibility, etc.)
- Create multiple game modes (classic, timed, obstacle course)
- Add sound effects and background music
- Implement high score tracking with local storage

### Potential Improvements
- Add menu system with settings
- Implement pause functionality
- Add visual effects and animations
- Create multiple snake skins/themes
- Add multiplayer support
- Implement AI opponent

### Known Limitations
- Single game mode only
- No persistent high scores
- No sound effects
- Basic visual design
- No difficulty settings

## 📄 License

This project is open source and available under the [MIT License](LICENSE).

## 🤝 Contributing

Contributions are welcome! Please feel free to submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

## 📞 Contact

For questions or support regarding this game, please open an issue in the repository.

---

**Built with ❤️ using Go and Ebiten**
