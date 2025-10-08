package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "index.html")
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 10<<20) // 10 MB
	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "Не удалось распарсить форму", http.StatusInternalServerError)
		return
	}

	file, _, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "Не удалось получить файл", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	content, err := io.ReadAll(file)
	if err != nil {
		http.Error(w, "Ошибка чтения файла", http.StatusInternalServerError)
		return
	}

	result, err := service.DetectAndConvert(string(content))
	if err != nil {
		http.Error(w, "Ошибка конвертации данных", http.StatusInternalServerError)
		return
	}

	filename := fmt.Sprintf("%d.txt", time.Now().UnixNano())

	outputPath := "./results"
	os.MkdirAll(outputPath, 0755)
	filePath := filepath.Join(outputPath, filename)

	err = os.WriteFile(filePath, []byte(result), 0644)
	if err != nil {
		log.Printf("Ошибка сохранения файла: %v", err)
		http.Error(w, "Ошибка сохранения результата", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)

	fmt.Fprintf(w, "Исходный текст:\n\n%s\n\n", content)
	fmt.Fprintf(w, "Результат сохранён в файл:\n\n%s\n\nСодержимое:\n\n%s", filename, result)
}
