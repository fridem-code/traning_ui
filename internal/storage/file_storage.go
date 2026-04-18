package storage

import (
	"encoding/json"
	"os"
	"path/filepath"

	"todo-wails/internal/models"
)

// FileStorage хранит задачи в JSON-файле на диске.
type FileStorage struct {
	filePath string
}

// NewFileStorage создаёт хранилище, привязанное к указанному файлу.
func NewFileStorage(filePath string) *FileStorage {
	// Убедимся, что директория существует
	dir := filepath.Dir(filePath)
	_ = os.MkdirAll(dir, 0755)

	return &FileStorage{filePath: filePath}
}

// Load читает все задачи из файла.
// Если файл не существует — возвращает пустой список (это нормально при первом запуске).
func (s *FileStorage) Load() ([]models.Task, error) {
	data, err := os.ReadFile(s.filePath)
	if os.IsNotExist(err) {
		return []models.Task{}, nil
	}
	if err != nil {
		return nil, err
	}

	var tasks []models.Task
	if err := json.Unmarshal(data, &tasks); err != nil {
		return nil, err
	}
	return tasks, nil
}

// Save записывает все задачи в файл, перезаписывая его целиком.
// Это простейший подход: при любом изменении — пересохраняем весь список.
func (s *FileStorage) Save(tasks []models.Task) error {
	data, err := json.MarshalIndent(tasks, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(s.filePath, data, 0644)
}
