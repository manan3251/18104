package models

type Depot struct {
	ID            int `json:"ID"`
	MechanicHours int `json:"MechanicHours"`
}

type Task struct {
	TaskID   string `json:"TaskID"`
	Duration int    `json:"Duration"`
	Impact   int    `json:"Impact"`
}

type Result struct {
	DepotID       int    `json:"depotId"`
	TotalImpact   int    `json:"totalImpact"`
	SelectedTasks []Task `json:"selectedTasks"`
}