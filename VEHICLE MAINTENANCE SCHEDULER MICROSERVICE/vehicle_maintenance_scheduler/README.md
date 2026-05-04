# Vehicle Maintenance Scheduler

## 🚀 Tech Stack

* Go (Golang)
* net/http (standard library)

## 📌 Problem Statement

Select the optimal set of vehicle maintenance tasks such that:

* Total duration does not exceed available mechanic hours
* Total impact is maximized

## 🧠 Approach

Used **0/1 Knapsack Algorithm (Dynamic Programming)**:

* Duration → Weight
* Impact → Value
* MechanicHours → Capacity

For each depot:

* Iterate through tasks
* Compute maximum achievable impact
* Backtrack to find selected tasks

## ⚙️ Features

* REST API endpoint: `/api/schedule`
* Logging middleware implemented
* Modular project structure (models, services, handlers, middleware)
* Clean and maintainable code

## ⚠️ Note

External APIs were returning empty or restricted data,
so **mock data** was used to demonstrate the functionality.

## ▶️ How to Run

```bash
go run .
```

## 🌐 API Endpoint

```text
GET http://localhost:3000/api/schedule
```

## 📸 Output

Refer to the attached screenshot (`api_output.png`) for sample output.
