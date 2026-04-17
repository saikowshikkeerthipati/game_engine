package main

import (
	"fmt"
	"game-engine/api"
	"game-engine/engine"
	"game-engine/simulator"
	"net/http"
)

func main() {
	eng := engine.NewGameEngine()
	handler := &api.Handler{Engine: eng}

	http.HandleFunc("/submit", handler.SubmitHandler)

	go func() {
		fmt.Println("Server running on :8080")
		http.ListenAndServe(":8080", nil)
	}()

	// Start simulation
	simulator.StartSimulation(1000)

	// Prevent exit
	select {}
}
