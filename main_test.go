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
	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(len(cafeList["moscow"]), 100)},
	}

	for _, req := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&count=%d", req.count)
		request := httptest.NewRequest(http.MethodGet, url, nil)
		response := httptest.NewRecorder()

		handler := http.HandlerFunc(mainHandle)
		handler.ServeHTTP(response, request)

		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())
		var cafeNames []string

		if body == "" {
			cafeNames = []string{}
		} else {
			rawNames := strings.Split(body, ",")
			for _, name := range rawNames {
				trimmed := strings.TrimSpace(name)
				if trimmed != "" {
					cafeNames = append(cafeNames, trimmed)
				}
			}
		}

		assert.Equal(t, req.want, len(cafeNames),
			"Для count=%d ожидалось %d кафе, но получено %d", req.count, req.want, len(cafeNames))
	}
}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{search: "фасоль", wantCount: 0},
		{search: "кофе", wantCount: 2},
		{search: "вилка", wantCount: 1},
	}

	for _, req := range requests {
		url := fmt.Sprintf("/cafe?city=moscow&search=%s", req.search)
		request := httptest.NewRequest(http.MethodGet, url, nil)
		response := httptest.NewRecorder()

		handler := http.HandlerFunc(mainHandle)
		handler.ServeHTTP(response, request)

		require.Equal(t, http.StatusOK, response.Code)

		body := strings.TrimSpace(response.Body.String())
		var cafeNames []string

		if body == "" {
			cafeNames = []string{}
		} else {
			rawNames := strings.Split(body, ",")
			for _, name := range rawNames {
				trimmed := strings.TrimSpace(name)
				if trimmed != "" {
					cafeNames = append(cafeNames, trimmed)
				}
			}
		}

		// Проверяем количество найденных кафе
		assert.Equal(t, req.wantCount, len(cafeNames),
			"Для search='%s' ожидалось %d кафе, но найдено %d",
			req.search, req.wantCount, len(cafeNames))

		// Проверяем, что каждое кафе содержит поисковую строку
		searchLower := strings.ToLower(req.search)
		for i, name := range cafeNames {
			nameLower := strings.ToLower(name)
			assert.True(t, strings.Contains(nameLower, searchLower),
				"Кафе №%d '%s' не содержит подстроку '%s'", i+1, name, req.search)
		}
	}
}
