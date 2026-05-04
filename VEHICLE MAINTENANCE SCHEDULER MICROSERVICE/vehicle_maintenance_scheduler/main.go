package main

import (
	"net/http"
	"vehicle_scheduler/handlers"
	"vehicle_scheduler/middleware"
)

func main() {
	mux := http.NewServeMux()

	mux.HandleFunc("/api/schedule", handlers.ScheduleHandler)

	loggedMux := middleware.Logger(mux)

	http.ListenAndServe(":3000", loggedMux)
}