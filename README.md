# Todo App — Wails v2 Boilerplate

Обучающий шаблон: Go + Wails v2 + Alpine.js + TailwindCSS.

## Структура проекта

```
todo-wails/
├── main.go                        ← Точка входа, Wails конфигурация
├── wails.json                     ← Конфиг проекта для Wails CLI
├── go.mod                         ← Go зависимости
│
├── internal/                      ← Весь backend код
│   ├── models/
│   │   └── task.go                ← Структура Task (модель данных)
│   ├── storage/
│   │   └── file_storage.go        ← Чтение/запись tasks.json
│   ├── services/
│   │   └── task_service.go        ← Бизнес-логика (CRUD над задачами)
│   └── app/
│       └── app.go                 ← Wails App: методы, доступные из JS
│
├── frontend/
│   ├── index.html                 ← Главная страница (Alpine.js разметка)
│   ├── app.js                     ← Alpine компонент (todoApp)
│   ├── vite.config.js             ← Vite сборщик
│   ├── package.json               ← NPM зависимости
│   ├── assets/
│   │   └── style.css              ← Tailwind + кастомные переменные
│   └── dist/                      ← Собранный frontend (генерируется)
│
└── data/
    └── tasks.json                 ← Данные (создаётся автоматически)
```

## Как работает

```
[JS/Alpine]  →  window.go.app.App.AddTask("title")
                        ↓
            [app.go]  App.AddTask()
                        ↓
          [service]  TaskService.Add()
                        ↓
          [storage]  FileStorage.Save()  →  tasks.json
```

Wails генерирует `window.go.*` автоматически из экспортированных методов App.

## Установка и запуск

### Требования

```bash
# Go 1.21+
go version

# Node.js 18+
node --version

# Wails CLI
go install github.com/wailsapp/wails/v2/cmd/wails@latest
wails doctor   # проверяет системные зависимости
```

### Запуск в режиме разработки

```bash
cd todo-wails

# Установить npm зависимости (первый раз)
cd frontend && npm install && cd ..

# Запустить dev-режим (hot reload)
wails dev
```

### Сборка

```bash
# Финальная сборка под текущую ОС
wails build

# Исполняемый файл появится в ./build/bin/
```

## Расширение проекта

| Что добавить | Где |
|---|---|
| Новые поля задачи (приоритет, дедлайн) | `models/task.go` + `services/task_service.go` |
| Новое API-действие | Метод в `app/app.go` → вызов в `app.js` |
| Другое хранилище (SQLite, БД) | Новый файл в `storage/`, поменять в `app.go` |
| Новый UI-компонент | Отдельный файл в `frontend/components/` |
