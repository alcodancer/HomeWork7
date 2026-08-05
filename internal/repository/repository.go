// internal/repository/repository.go
package repository

import (
	"chess/internal/model/board"
	"chess/internal/model/game"
	"chess/internal/model/player"
	"fmt"
	"sync"
	"time"
)

// Entity интерфейс для всех сущностей
type Entity interface {
	GetID() int
}

// Repository интерфейс для работы с хранилищем
type Repository interface {
	Save(entity interface{})
	GetPlayers() []*player.Player
	GetGames() []*game.Game
	GetMoves() []game.Move
	GetBoards() []*board.Board
	GetMovesByGameID(gameID int) []game.Move
	ClearAll()
}

type repository struct {
	players []*player.Player
	games   []*game.Game
	moves   []game.Move
	boards  []*board.Board
	mu      sync.RWMutex
}

func NewRepository() Repository {
	return &repository{
		players: make([]*player.Player, 0),
		games:   make([]*game.Game, 0),
		moves:   make([]game.Move, 0),
		boards:  make([]*board.Board, 0),
	}
}

func (r *repository) Save(entity interface{}) {
	r.mu.Lock()
	defer r.mu.Unlock()

	switch v := entity.(type) {
	case *player.Player:
		r.players = append(r.players, v)
	case *game.Game:
		r.games = append(r.games, v)
	case game.Move:
		r.moves = append(r.moves, v)
	case *board.Board:
		r.boards = append(r.boards, v)
	default:
		fmt.Printf("[Repository] Неизвестный тип: %T\n", v)
	}
}

func (r *repository) GetPlayers() []*player.Player {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.players
}

func (r *repository) GetGames() []*game.Game {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.games
}

func (r *repository) GetMoves() []game.Move {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.moves
}

func (r *repository) GetBoards() []*board.Board {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.boards
}

func (r *repository) GetMovesByGameID(gameID int) []game.Move {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	var result []game.Move
	for _, move := range r.moves {
		if move.GetGameID() == gameID {
			result = append(result, move)
		}
	}
	return result
}

func (r *repository) ClearAll() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.players = make([]*player.Player, 0)
	r.games = make([]*game.Game, 0)
	r.moves = make([]game.Move, 0)
	r.boards = make([]*board.Board, 0)
}