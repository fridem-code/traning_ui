package models

import "time"

// Task — основная структура задачи.
// Используется во всех слоях: storage, service, handler/app.
type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}
