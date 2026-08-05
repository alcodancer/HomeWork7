// main.go
package main

import (
	"chess/internal/model/player"
	"chess/internal/repository"
	"chess/internal/service"
	"chess/internal/logger"
	"fmt"
	"bufio"
	"os"
	"strconv"
	"strings"
	"time"
)

func main() {
	// Создаем репозиторий
	repo := repository.NewRepository()

	// Создаем сервис
	gameService := service.NewGameService(repo)

	// Создаем логгер
	logger := logger.NewLogger(repo)
	logger.Start()
	defer logger.Stop()

	scanner := bufio.NewScanner(os.Stdin)

	fmt.Println("=== ШАХМАТЫ ===")
	fmt.Println("Выберите режим:")
	fmt.Println("1. Одна доска (ручной режим)")
	fmt.Println("2. Много досок (авто-симуляция)")
	fmt.Print("Ваш выбор: ")

	scanner.Scan()
	mode := strings.TrimSpace(scanner.Text())

	switch mode {
	case "1":
		runSingleBoard(gameService, scanner)
	case "2":
		runMultiBoard(gameService)
	default:
		fmt.Println("Неверный выбор")
	}
}

func runSingleBoard(gameService *service.GameService, scanner *bufio.Scanner) {
	// Запрашиваем имена игроков
	player1 := askPlayerName("первого", 1)
	player2 := askPlayerName("второго", 2)

	// Запрашиваем размер доски
	boardSize := askBoardSize()

	// Инициализируем игру
	gameID := gameService.InitGame(boardSize, player1, player2)

	// Получаем состояние игры
	state := gameService.GetGameState(gameID)
	if state == nil {
		fmt.Println("Ошибка создания игры")
		return
	}

	// Показываем доску
	displayBoard(state)

	// Основной игровой цикл
	for !state.Game.IsFinished() {
		fmt.Printf("\nХод игрока %d: %s\n", state.CurrentPlayer+1,
			[]*player.Player{state.Player1, state.Player2}[state.CurrentPlayer].GetName())
		fmt.Print("Введите ход (например: A1 B2) или команду: ")

		if !scanner.Scan() {
			break
		}

		input := strings.TrimSpace(scanner.Text())
		if input == "" {
			continue
		}

		parts := strings.Fields(input)
		if len(parts) == 0 {
			continue
		}

		switch strings.ToLower(parts[0]) {
		case "сдался":
			state.mu.Lock()
			state.Game.SetFinished(true)
			state.Game.SetWinner(2 - state.CurrentPlayer)
			state.mu.Unlock()
			displayBoard(state)
			fmt.Printf("Игрок %d сдался!\n", state.CurrentPlayer+1)

		case "выход":
			fmt.Println("Выход из игры...")
			gameService.Stop()
			return

		default:
			// Обработка хода
			if len(parts) != 2 {
				fmt.Println("Неверный формат. Используйте: A1 B2")
				continue
			}

			from := parts[0]
			to := parts[1]

			fromRow, fromCol, err1 := parseCell(from)
			toRow, toCol, err2 := parseCell(to)

			if err1 != nil || err2 != nil {
				fmt.Println("Неверный формат клетки. Используйте: A1 B2")
				continue
			}

			// Корректируем индексы для внутреннего представления
			fromRow--
			fromCol--
			toRow--
			toCol--

			success := gameService.MakeMove(gameID, fromRow, fromCol, toRow, toCol)
			if success {
				displayBoard(state)
			} else {
				fmt.Println("Ход не удался. Попробуйте снова.")
			}
		}
	}

	// Вывод итогов игры
	fmt.Println("\n=== ИГРА ЗАВЕРШЕНА ===")
	if winner := state.Game.GetWinner(); winner > 0 {
		fmt.Printf("Победил игрок %d: %s\n", winner,
			[]*player.Player{state.Player1, state.Player2}[winner-1].GetName())
	} else {
		fmt.Println("Ничья!")
	}
	fmt.Printf("Всего ходов: %d\n", state.Game.GetCurrentTurn())
}

func runMultiBoard(gameService *service.GameService) {
	fmt.Print("Сколько досок создать? ")
	var numBoards int
	fmt.Scan(&numBoards)

	if numBoards < 1 {
		numBoards = 1
	}
	if numBoards > 10 {
		numBoards = 10
	}

	fmt.Print("Какой размер доски? ")
	boardSize := askBoardSize()

	fmt.Printf("\nЗапуск симуляции на %d досках размером %dx%d...\n", numBoards, boardSize, boardSize)
	fmt.Println("Нажмите Enter для выхода...")

	gameService.StartMultiBoardSimulation(numBoards, boardSize)

	// Ждем нажатия Enter
	bufio.NewScanner(os.Stdin).Scan()

	gameService.Stop()
	fmt.Println("\nСимуляция остановлена")
}

func askPlayerName(order string, id int) *player.Player {
	var name string
	fmt.Printf("Как зовут %s игрока? ", order)
	fmt.Scan(&name)
	return player.NewPlayer(name, id)
}

func askBoardSize() int {
	var size int
	fmt.Print("Какое будет размер игрового поля? ")
	fmt.Scan(&size)
	if size < 4 {
		size = 4
	}
	if size > 20 {
		size = 20
	}
	return size
}

func displayBoard(state *service.GameState)