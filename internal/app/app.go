package app

import (
	"context"
	"os"
	"path/filepath"

	"todo-wails/internal/models"
	"todo-wails/internal/services"
	"todo-wails/internal/storage"
)

// App — главная структура, которая связывает frontend с backend через Wails.
// Методы этой структуры автоматически становятся доступны в JS через window.go.*
type App struct {
	service *services.TaskService
}

// NewApp создаёт экземпляр App (без инициализации — она происходит в Startup).
func NewApp() *App {
	return &App{}
}

// Startup вызывается Wails при запуске приложения.
// Здесь мы инициализируем все зависимости: storage → service.
func (a *App) Startup(ctx context.Context) {
	// Сохраняем tasks.json рядом с исполняемым файлом
	exePath, _ := os.Executable()
	dataDir := filepath.Join(filepath.Dir(exePath), "data")
	filePath := filepath.Join(dataDir, "tasks.json")

	store := storage.NewFileStorage(filePath)

	svc, err := services.NewTaskService(store)
	if err != nil {
		// В реальном приложении — показать диалог ошибки
		panic(err)
	}
	a.service = svc
}

// --- Методы, доступные из JavaScript ---

// GetTasks возвращает все задачи.
// В JS: const tasks = await window.go.app.App.GetTasks()
func (a *App) GetTasks() []models.Task {
	return a.service.GetAll()
}

// AddTask создаёт новую задачу с указанным заголовком.
// В JS: const task = await window.go.app.App.AddTask("Купить молоко")
func (a *App) AddTask(title string) (models.Task, error) {
	return a.service.Add(title)
}

// ToggleTask переключает статус задачи (done / not done).
// В JS: await window.go.app.App.ToggleTask(id)
func (a *App) ToggleTask(id string) (models.Task, error) {
	return a.service.Toggle(id)
}

// DeleteTask удаляет задачу по ID.
// В JS: await window.go.app.App.DeleteTask(id)
func (a *App) DeleteTask(id string) error {
	return a.service.Delete(id)
}
