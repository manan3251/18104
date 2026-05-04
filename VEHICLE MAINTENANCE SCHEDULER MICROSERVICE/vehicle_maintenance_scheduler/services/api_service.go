package services

import "vehicle_scheduler/models"

// GetDepots returns mock depot data
// (External API is restricted, so using static data)
func GetDepots() ([]models.Depot, error) {

	depots := []models.Depot{
		{ID: 1, MechanicHours: 60},
		{ID: 2, MechanicHours: 120},
		{ID: 3, MechanicHours: 90},
		{ID: 4, MechanicHours: 150},
	}

	return depots, nil
}

// GetTasks returns mock task data
func GetTasks() ([]models.Task, error) {

	tasks := []models.Task{
		{TaskID: "1", Duration: 1, Impact: 5},
		{TaskID: "2", Duration: 5, Impact: 9},
		{TaskID: "3", Duration: 6, Impact: 10},
		{TaskID: "4", Duration: 3, Impact: 7},
		{TaskID: "5", Duration: 4, Impact: 6},
		{TaskID: "6", Duration: 2, Impact: 4},
		{TaskID: "7", Duration: 7, Impact: 11},
	}

	return tasks, nil
}