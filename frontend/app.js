// app.js — вся логика фронтенда через Alpine.js
// Wails автоматически генерирует window.go.app.App с методами из Go

document.addEventListener('alpine:init', () => {
  Alpine.data('todoApp', () => ({
    // --- Состояние ---
    tasks: [],
    newTitle: '',
    filter: 'all',     // 'all' | 'active' | 'done'
    loading: true,
    error: null,

    // --- Инициализация: загружаем задачи из Go ---
    async init() {
      try {
        this.tasks = await window.go.app.App.GetTasks() ?? [];
      } catch (e) {
        this.error = 'Не удалось загрузить задачи';
        console.error(e);
      } finally {
        this.loading = false;
      }
    },

    // --- Вычисляемые свойства ---

    // Задачи с учётом текущего фильтра
    get filteredTasks() {
      if (this.filter === 'active') return this.tasks.filter(t => !t.done);
      if (this.filter === 'done')   return this.tasks.filter(t => t.done);
      return this.tasks;
    },

    // Счётчики для статусной строки
    get totalCount()  { return this.tasks.length; },
    get doneCount()   { return this.tasks.filter(t => t.done).length; },
    get activeCount() { return this.tasks.filter(t => !t.done).length; },

    // --- Методы ---

    // Добавить задачу
    async addTask() {
      const title = this.newTitle.trim();
      if (!title) return;

      try {
        const task = await window.go.app.App.AddTask(title);
        this.tasks.unshift(task); // добавляем в начало для видимости
        this.newTitle = '';
      } catch (e) {
        this.error = e.toString();
        console.error(e);
      }
    },

    // Переключить статус задачи
    async toggleTask(id) {
      try {
        const updated = await window.go.app.App.ToggleTask(id);
        const idx = this.tasks.findIndex(t => t.id === id);
        if (idx !== -1) this.tasks[idx] = updated;
      } catch (e) {
        this.error = e.toString();
        console.error(e);
      }
    },

    // Удалить задачу
    async deleteTask(id) {
      try {
        await window.go.app.App.DeleteTask(id);
        this.tasks = this.tasks.filter(t => t.id !== id);
      } catch (e) {
        this.error = e.toString();
        console.error(e);
      }
    },

    // Отправить форму по Enter
    handleKeydown(e) {
      if (e.key === 'Enter') this.addTask();
    },

    // Сбросить ошибку
    clearError() {
      this.error = null;
    },
  }));
});
