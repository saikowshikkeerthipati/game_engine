package api

import (
    "encoding/json"
    "net/http"
    "game-engine/engine"
    "game-engine/model"
)

type Handler struct {
    Engine *engine.GameEngine
}

func (h *Handler) SubmitHandler(w http.ResponseWriter, r *http.Request) {
    var req model.UserResponse

    err := json.NewDecoder(r.Body).Decode(&req)
    if err != nil {
        http.Error(w, "Invalid Request", http.StatusBadRequest)
        return
    }

    // Process in goroutine (non-blocking)
    go h.Engine.ProcessResponse(req)

    w.WriteHeader(http.StatusOK)
}