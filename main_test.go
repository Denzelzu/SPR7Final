package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCafeNegative(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorrect count"},
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v.request, nil)
		handler.ServeHTTP(response, req)

		assert.Equal(t, v.status, response.Code)
		assert.Equal(t, v.message, strings.TrimSpace(response.Body.String()))
	}
}

func TestCafeWhenOk(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []string{
		"/cafe?count=2&city=moscow",
		"/cafe?city=tula",
		"/cafe?city=moscow&search=ложка",
	}
	for _, v := range requests {
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", v, nil)

		handler.ServeHTTP(response, req)

		assert.Equal(t, http.StatusOK, response.Code)
	}
}

func TestCafeCount(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	// Полное количество кафе в Москве для проверки count=100
	totalMoscowCafes := len(cafeList["moscow"])

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		// Ожидается минимум из общего количества кафе и 100
		{count: 100, want: totalMoscowCafes},
	}

	for _, v := range requests {
		// Используем город "moscow" для всех запросов
		url := fmt.Sprintf("/cafe?city=moscow&count=%d", v.count)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)

		// require.Equal() для проверки успешного выполнения запроса
		require.Equal(t, http.StatusOK, response.Code, "Запрос должен быть успешным для count=%d", v.count)

		// Получаем тело ответа и удаляем пробелы
		body := strings.TrimSpace(response.Body.String())

		// Если тело ответа пустое, то длина слайса должна быть 0.
		// Если не пустое, разбиваем по запятой.
		var gotCafes []string
		if body != "" {
			gotCafes = strings.Split(body, ",")
		}

		// assert.Equal() для проверки корректности результатов
		assert.Equal(t, v.want, len(gotCafes), "Для count=%d ожидалось %d кафе, получено %d", v.count, v.want, len(gotCafes))
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0}, // Не возвращается ни одного кафе
		{search: "кофе", wantCount: 2},   // "Мир кофе", "Кофе и завтраки"
		{search: "вилка", wantCount: 1},  // "Ложка и вилка"
	}

	for _, v := range requests {
		url := fmt.Sprintf("/cafe?city=%s&search=%s", city, v.search)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", url, nil)
		handler.ServeHTTP(response, req)

		// require.Equal() для проверки успешного выполнения запроса
		require.Equal(t, http.StatusOK, response.Code, "Запрос должен быть успешным для search=%s", v.search)

		// Получаем тело ответа и удаляем пробелы
		body := strings.TrimSpace(response.Body.String())

		var gotCafes []string
		if body != "" {
			gotCafes = strings.Split(body, ",")
		}

		//Проверяем количество найденных кафе
		assert.Equal(t, v.wantCount, len(gotCafes), "Для search=%s ожидалось %d кафе, получено %d", v.search, v.wantCount, len(gotCafes))

		expectedSubstring := strings.ToLower(v.search)
		for _, cafeName := range gotCafes {
			actualNameLower := strings.ToLower(cafeName)

			// для проверки корректности результатов
			assert.True(t, strings.Contains(actualNameLower, expectedSubstring),
				"Кафе '%s' не содержит искомую подстроку '%s'", cafeName, v.search)
		}
	}
}
