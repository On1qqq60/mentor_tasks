package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorReset  = "\033[0m"
)

type Result struct {
	Date     string `json:"date"`
	Outcome  string `json:"outcome"`
	Attempts int    `json:"attempts"`
}

func main() {
	fmt.Println("Игра 'Угадай число' началась!")

	for {
		playGame()
		if !askPlayAgain() {
			fmt.Println("Спасибо за игру!")
			break
		}
	}
}

func playGame() {
	difficulty := getDifficulty()
	target, maxAttempts := getGameSettings(difficulty)

	var history []int
	var won bool

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		fmt.Printf("%sПопытка #%d из %d%s\n", ColorYellow, attempt, maxAttempts, ColorReset)

		if len(history) > 0 {
			fmt.Printf("Ваши предыдущие попытки: %v\n", history)
		}

		guess := getValidGuess()
		history = append(history, guess)

		if guess == target {
			fmt.Printf("%sВы угадали!%s\n", ColorGreen, ColorReset)
			won = true
			break
		} else if guess < target {
			fmt.Println("Секретное число больше👆")
		} else {
			fmt.Println("Секретное число меньше👇")
		}

		fmt.Println(Clue(target, guess))
		fmt.Println()
	}

	if !won {
		fmt.Printf("%sВы проиграли!%s\n", ColorRed, ColorReset)
		fmt.Printf("Секретное число было: %d\n", target)
	}

	saveResult(won, len(history))
}

func Clue(target, predict int) string {
	res := int(math.Abs(float64(target - predict)))

	if res <= 5 {
		return "🔥 Горячо"
	} else if res <= 15 {
		return "🙂 Тепло"
	} else {
		return "❄️ Холодно"
	}
}

func saveResult(won bool, attempts int) {
	outcome := "loss"
	if won {
		outcome = "win"
	}

	res := Result{
		Date:     time.Now().Format("2006-01-02 15:04:05"),
		Outcome:  outcome,
		Attempts: attempts,
	}

	data, _ := json.MarshalIndent(res, "", "  ")
	file, _ := os.OpenFile("results.json", os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	defer file.Close()
	file.Write(data)
	file.WriteString("\n")
}

func getDifficulty() int {
	for {
		fmt.Println("Выбери уровень сложности:")
		fmt.Println("1) Easy   (1-50,  15 попыток)")
		fmt.Println("2) Medium (1-100, 10 попыток)")
		fmt.Println("3) Hard   (1-200, 5 попыток)")

		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		choice, err := strconv.Atoi(input)
		if err == nil && choice >= 1 && choice <= 3 {
			return choice
		}
		fmt.Println("Такой сложности не существует, попробуйте снова.\n")
	}
}

func getGameSettings(difficulty int) (target, maxAttempts int) {
	switch difficulty {
	case 1:
		return rand.Intn(50) + 1, 15
	case 2:
		return rand.Intn(100) + 1, 10
	case 3:
		return rand.Intn(200) + 1, 5
	default:
		return rand.Intn(100) + 1, 10
	}
}

func getValidGuess() int {
	for {
		fmt.Print("Назови число: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		guess, err := strconv.Atoi(input)
		if err != nil {
			fmt.Println("Пожалуйста, введите целое число!")
			continue
		}
		return guess
	}
}

func askPlayAgain() bool {
	for {
		fmt.Print("Сыграть ещё раз? (y/n): ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(strings.ToLower(input))

		if input == "y" {
			return true
		} else if input == "n" {
			return false
		}
		fmt.Println("Нет такого варианта ответа, введите y или n.")
	}
}
