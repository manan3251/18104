package handlers

import (
	"encoding/json"
	"net/http"
	"vehicle_scheduler/models"
	"vehicle_scheduler/services"
)

func ScheduleHandler(w http.ResponseWriter, r *http.Request) {

	depots, _ := services.GetDepots()
	tasks, _ := services.GetTasks()

	results := []models.Result{}

	for _, depot := range depots {
		selected, total := services.GetBestTasks(tasks, depot.MechanicHours)

		results = append(results, models.Result{
			DepotID:       depot.ID,
			TotalImpact:   total,
			SelectedTasks: selected,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}