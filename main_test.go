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
	//handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: min(len(cafeList["moskow"]), 100)},
	}
	for _, req := range requests {
		//создаем  запрос с параметрами
		url := "/cafe?city=moscow&count=" + fmt.Sprintf("$d, reg.count")
		request := httptest.NewRequest(http.MethodGet, url, nil)
		response := httptest.NewRecorder()

		//вызываем обработчик
		handler := http.HandlerFunc(mainHandle)
		handler.ServeHTTP(response, request)

		//проверяем статус ответа
		require.Equal(t, http.StatusOK, response.Code)

		//обрабатываем тело ответа
		body := strings.TrimSpace(response.Body.String())
		var cafeNames []string
		if body != "" {
			cafeNames = strings.Split(body, ", ")
		} else {
			cafeNames = []string{}
		}

		// проверяем количество кафе
		assert.Equal(t, req.want, len(cafeNames))
	}
}
