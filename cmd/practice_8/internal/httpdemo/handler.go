package httpdemo

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
)

// Структура входящего запроса для создания задачи.
type createTaskRequest struct {
	Title    string `json:"title"`
	Priority int    `json:"priority"`
}

// NewHandler создаёт HTTP-обработчики.
func NewHandler(store *Store) http.Handler {
	mux := http.NewServeMux()

	// GET /health — проверка работоспособности сервера.
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})

	// GET /tasks — получение списка задач.
	mux.HandleFunc("GET /tasks", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(store.List())
	})

	// POST /tasks — создание новой задачи.
	mux.HandleFunc("POST /tasks", func(w http.ResponseWriter, r *http.Request) {

		// Проверяем Content-Type.
		contentType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || contentType != "application/json" {
			http.Error(w, "ожидается application/json", http.StatusUnsupportedMediaType)
			return
		}

		// Ограничиваем размер тела запроса до 1 МБ.
		r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

		// Создаём JSON-декодер.
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var input createTaskRequest

		// Декодируем JSON.
		if err := decoder.Decode(&input); err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				http.Error(w, "тело запроса слишком большое", http.StatusRequestEntityTooLarge)
				return
			}

			http.Error(w, "некорректный JSON", http.StatusBadRequest)
			return
		}

		// Проверяем отсутствие дополнительных данных.
		if err := decoder.Decode(&struct{}{}); err != io.EOF {
			http.Error(w, "после JSON обнаружены лишние данные", http.StatusBadRequest)
			return
		}

		// Добавляем задачу в хранилище.
		task, err := store.Add(input.Title, input.Priority)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		// Отправляем созданную задачу клиенту.
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(task)
	})

	return mux
}
