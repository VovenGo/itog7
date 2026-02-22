package main

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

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

func TestCafeCount(t *testing.T) {
	maxMoscow := len(cafeList["moscow"])
	requests := []struct {
		count int
		want  int
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 2, want: 2},
		{count: 100, want: maxMoscow},
	}
	handler := http.HandlerFunc(mainHandle)

	for _, v := range requests {
		request := "/cafe?city=moscow&count=" + strconv.Itoa(v.count)

		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)
		body, _ := io.ReadAll(response.Body)

		cafeArr := strings.Split(string(body), ",")
		resCounts := len(cafeArr)

		if cafeArr[0] == "" {
			resCounts = 0
		}

		//fmt.Printf("resCounts=%d, counts=%d\n", resCounts, counts)
		assert.Equal(t, v.want, resCounts)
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

	handler := http.HandlerFunc(mainHandle)

	for _, v := range requests {
		request := "/cafe?city=moscow&search=" + v.search
		// правим
		response := httptest.NewRecorder()
		req := httptest.NewRequest("GET", request, nil)

		handler.ServeHTTP(response, req)
		body, _ := io.ReadAll(response.Body)
		//сюда потом кол-во
		cafeArr := strings.Split(string(body), ",")
		resCounts := len(cafeArr)

		if cafeArr[0] == "" {
			resCounts = 0
		}
		assert.Equal(t, v.wantCount, resCounts)

		if !strings.Contains(string(body), v.search) && (resCounts != 0) {
			t.Errorf("Вернулись варинаты не содержащие поисковый запрос")
		}
	}
}
