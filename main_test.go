package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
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
		{0, 0},
		{1, 1},
		{2, 2},
		{100, 5},
	}

	handler := http.HandlerFunc(mainHandle)

	for _, v := range requests {
		var answer int
		response := httptest.NewRecorder()
		path := fmt.Sprintf("/cafe?city=moscow&count=%d", v.count)
		req := httptest.NewRequest("GET", path, nil)
		handler.ServeHTTP(response, req)
		assert.Equal(t, http.StatusOK, response.Code)
		body := response.Body.String()
		if body == "" {
			answer = 0
		} else {
			answer = len(strings.Split(body, ","))
		}

		assert.Equal(t, v.want, answer)
	}

}

func TestCafeSearch(t *testing.T) {
	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}
	handler := http.HandlerFunc(mainHandle)
	for _, v := range requests {
		var answer []string
		response := httptest.NewRecorder()
		path := fmt.Sprintf("/cafe?city=moscow&search=%s", v.search)
		req := httptest.NewRequest("GET", path, nil)
		handler.ServeHTTP(response, req)
		assert.Equal(t, http.StatusOK, response.Code)
		body := strings.ToLower(response.Body.String())
		if body != "" {
			answer = strings.Split(body, ",")
		}
		assert.Equal(t, v.wantCount, len(answer))
		for _, i := range answer {
			assert.True(t, strings.Contains(strings.ToLower(i), v.search))
		}
	}
}
