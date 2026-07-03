// Snake Game in Go
// Run: go run snake.go

package main

import (
	"fmt"
	"math/rand"
	"os"
	"os/exec"
	"time"
)

const W, H = 20, 20

type Point struct{ X, Y int }

var (
	snake    []Point
	dirX, dirY int
	score    int
	food     Point
	gameOver bool
)

func placeFood() {
	food = Point{rand.Intn(W), rand.Intn(H)}
}

func contains(ps []Point, p Point) bool {
	for _, v := range ps {
		if v == p { return true }
	}
	return false
}

func clear() {
	cmd := exec.Command("cmd", "/c", "cls")
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func draw() {
	clear()
	fmt.Printf("\n  Score: %d\n  ", score)
	for i := 0; i < W+2; i++ { fmt.Print("#") }
	fmt.Println()
	for y := 0; y < H; y++ {
		fmt.Print("  #")
		for x := 0; x < W; x++ {
			if snake[0].X == x && snake[0].Y == y { fmt.Print("O")
			} else if contains(snake, Point{x, y}) { fmt.Print("o")
			} else if food.X == x && food.Y == y { fmt.Print("*")
			} else { fmt.Print(" ") }
		}
		fmt.Println("#")
	}
	fmt.Print("  ")
	for i := 0; i < W+2; i++ { fmt.Print("#") }
	fmt.Println("\n  WASD to move, Q to quit")
}

func update() {
	head := Point{snake[0].X + dirX, snake[0].Y + dirY}
	if head.X < 0 || head.X >= W || head.Y < 0 || head.Y >= H {
		gameOver = true; return
	}
	if contains(snake, head) { gameOver = true; return }
	snake = append([]Point{head}, snake...)
	if head == food { score++; placeFood()
	} else { snake = snake[:len(snake)-1] }
}

func main() {
	rand.Seed(time.Now().UnixNano())
	snake = []Point{{W/2, H/2}, {W/2, H/2 - 1}, {W/2, H/2 - 2}}
	dirX, dirY = 0, 1
	placeFood()

	for !gameOver {
		draw()
		fmt.Print("  Direction: ")
		var input string
		fmt.Scanln(&input)
		switch input {
		case "w", "W": if dirY != 1 { dirX, dirY = 0, -1 }
		case "s", "S": if dirY != -1 { dirX, dirY = 0, 1 }
		case "a", "A": if dirX != 1 { dirX, dirY = -1, 0 }
		case "d", "D": if dirX != -1 { dirX, dirY = 1, 0 }
		case "q", "Q": gameOver = true
		}
		update()
	}
	fmt.Printf("\n  Game Over! Final Score: %d\n", score)
}
