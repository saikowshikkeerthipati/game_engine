package engine

import (
    "fmt"
    "sync"
    "time"
    "game-engine/model"
)

type GameEngine struct {
    WinnerFound bool
    WinnerID    int
    Once        sync.Once
    StartTime   time.Time

    // Bonus metrics
    CorrectCount   int
    IncorrectCount int
    Mutex          sync.Mutex
}

func NewGameEngine() *GameEngine {
    return &GameEngine{
        StartTime: time.Now(),
    }
}

func (g *GameEngine) ProcessResponse(resp model.UserResponse) {
    
    // Track metrics safely
    g.Mutex.Lock()
    if resp.IsCorrect {
        g.CorrectCount++
    } else {
        g.IncorrectCount++
    }
    g.Mutex.Unlock()

    if resp.IsCorrect {
        g.Once.Do(func() {
            g.WinnerFound = true
            g.WinnerID = resp.UserID

            duration := time.Since(g.StartTime)

            fmt.Println("🏆 Winner:", g.WinnerID)
            fmt.Println("⏱ Time Taken:", duration)
            fmt.Println("✅ Correct:", g.CorrectCount)
            fmt.Println("❌ Incorrect:", g.IncorrectCount)
        })
    }
}