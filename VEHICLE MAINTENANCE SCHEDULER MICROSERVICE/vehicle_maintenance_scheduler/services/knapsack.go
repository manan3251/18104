package services

import "vehicle_scheduler/models"

func GetBestTasks(tasks []models.Task, maxHours int) ([]models.Task, int) {
	n := len(tasks)

	dp := make([][]int, n+1)
	for i := range dp {
		dp[i] = make([]int, maxHours+1)
	}

	for i := 1; i <= n; i++ {
		for w := 0; w <= maxHours; w++ {
			if tasks[i-1].Duration <= w {
				a := dp[i-1][w]
				b := tasks[i-1].Impact + dp[i-1][w-tasks[i-1].Duration]

				if b > a {
					dp[i][w] = b
				} else {
					dp[i][w] = a
				}
			} else {
				dp[i][w] = dp[i-1][w]
			}
		}
	}

	// backtrack
	w := maxHours
	selected := []models.Task{}

	for i := n; i > 0; i-- {
		if dp[i][w] != dp[i-1][w] {
			selected = append(selected, tasks[i-1])
			w -= tasks[i-1].Duration
		}
	}

	return selected, dp[n][maxHours]
}