package simulator

import (
    "bytes"
    "encoding/json"
    "math/rand"
    "net/http"
    "sync"
    "time"
    "game-engine/model"
)

func StartSimulation(n int) {
    var wg sync.WaitGroup

    for i := 1; i <= n; i++ {
        wg.Add(1)

        go func(userID int) {
            defer wg.Done()

            delay := rand.Intn(1000) + 10
            time.Sleep(time.Duration(delay) * time.Millisecond)

            resp := model.UserResponse{
                UserID:   userID,
                IsCorrect: rand.Intn(2) == 1,
            }

            body, _ := json.Marshal(resp)

            http.Post("http://localhost:8080/submit",
                "application/json",
                bytes.NewBuffer(body),
            )

        }(i)
    }

    wg.Wait()
}