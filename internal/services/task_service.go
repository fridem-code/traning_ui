package services

import (
	"fmt"
	"time"

	"todo-wails/internal/models"
	"todo-wails/internal/storage"
)

// TaskService содержит бизнес-логику работы с задачами.
// Он не знает ничего о том, как данные отображаются (frontend)
// и не знает деталей хранения (storage) — только использует интерфейс.
type TaskService struct {
	store *storage.FileStorage
	tasks []models.Task // задачи хранятся в памяти во время работы
}

// NewTaskService создаёт сервис и сразу загружает задачи из хранилища.
func NewTaskService(store *storage.FileStorage) (*TaskService, error) {
	tasks, err := store.Load()
	if err != nil {
		return nil, fmt.Errorf("не удалось загрузить задачи: %w", err)
	}
	return &TaskService{store: store, tasks: tasks}, nil
}

// GetAll возвращает все задачи.
func (s *TaskService) GetAll() []models.Task {
	return s.tasks
}

// Add создаёт новую задачу и сохраняет список.
func (s *TaskService) Add(title string) (models.Task, error) {
	if title == "" {
		return models.Task{}, fmt.Errorf("название задачи не может быть пустым")
	}

	task := models.Task{
		ID:        generateID(),
		Title:     title,
		Done:      false,
		CreatedAt: time.Now(),
	}

	s.tasks = append(s.tasks, task)
	return task, s.persist()
}

// Toggle переключает статус задачи done/not done.
func (s *TaskService) Toggle(id string) (models.Task, error) {
	for i, t := range s.tasks {
		if t.ID == id {
			s.tasks[i].Done = !s.tasks[i].Done
			return s.tasks[i], s.persist()
		}
	}
	return models.Task{}, fmt.Errorf("задача с id %s не найдена", id)
}

// Delete удаляет задачу по ID.
func (s *TaskService) Delete(id string) error {
	for i, t := range s.tasks {
		if t.ID == id {
			// Удаляем элемент из слайса, сохраняя порядок
			s.tasks = append(s.tasks[:i], s.tasks[i+1:]...)
			return s.persist()
		}
	}
	return fmt.Errorf("задача с id %s не найдена", id)
}

// persist сохраняет текущее состояние tasks в файл.
// Вызывается после каждого изменения.
func (s *TaskService) persist() error {
	return s.store.Save(s.tasks)
}

// generateID генерирует простой уникальный ID на основе времени.
// В реальном проекте использовали бы uuid-библиотеку.
func generateID() string {
	return fmt.Sprintf("%d", time.Now().UnixNano())
}
