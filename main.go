package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"

	"github.com/ChimeraCoder/gojson"
)

// Структура для приема JSON от фронтенда
type GenerateRequest struct {
	JsonInput string `json:"json_input"`
}

// Структура для отправки ответа фронтенду
type GenerateResponse struct {
	GoStruct string `json:"go_struct"`
	Error    string `json:"error"`
}

func main() {
	// 1. Обработчик для статических файлов (HTML, CSS, JS)
	fs := http.FileServer(http.Dir("./static"))
	http.Handle("/", fs)

	// 2. API-ручка для генерации структуры
	http.HandleFunc("/generate", generateHandler)

	// 3. Запуск сервера
	port := "8080"
	fmt.Printf("Сервер запущен на http://localhost:%s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

// Обработчик /generate
func generateHandler(w http.ResponseWriter, r *http.Request) {
	// Проверяем, что это POST-запрос
	if r.Method != http.MethodPost {
		http.Error(w, "Метод не поддерживается", http.StatusMethodNotAllowed)
		return
	}

	// Декодируем JSON из тела запроса
	var req GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Некорректный запрос", http.StatusBadRequest)
		return
	}

	// Проверяем, что JSON не пустой
	if req.JsonInput == "" {
		sendJSONResponse(w, GenerateResponse{Error: "JSON не может быть пустым"}, http.StatusBadRequest)
		return
	}

	// Используем библиотеку gojson для генерации структуры
	// Имя корневой структуры по умолчанию будет "MyStruct"
	structBytes, err := gojson.Generate(strings.NewReader(req.JsonInput), gojson.ParseJson, "MyStruct", "main", []string{"json"}, false, true)
	if err != nil {
		// Если gojson вернул ошибку (например, невалидный JSON), отправляем ее клиенту
		errorMsg := fmt.Sprintf("Ошибка генерации: %v", err)
		sendJSONResponse(w, GenerateResponse{Error: errorMsg}, http.StatusBadRequest)
		return
	}

	// Отправляем успешный ответ
	resp := GenerateResponse{
		GoStruct: string(structBytes),
	}
	sendJSONResponse(w, resp, http.StatusOK)
}

// Вспомогательная функция для отправки JSON-ответов
func sendJSONResponse(w http.ResponseWriter, data interface{}, statusCode int) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("Ошибка при отправке JSON-ответа: %v", err)
	}
}
