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

		fmt.Println(response.Body.String())
	}
}

func TestCafeBadRequest(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)

	requests := []struct {
		request string
		status  int
		message string
	}{
		{"/cafe", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=omsk", http.StatusBadRequest, "unknown city"},
		{"/cafe?city=tula&count=na", http.StatusBadRequest, "incorect count"},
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
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	requests := []struct {
		count int
		want  int
	}{
		{0, 0},
		{1, 1},
		{2, 2},
		{100, len(cafeList[city])},
	}

	for _, v := range requests {
		url := fmt.Sprintf("/cafes?count=%d&city=%s", v.count, city)

		req := httptest.NewRequest("GET", url, nil)
		response := httptest.NewRecorder()

		handler.ServeHTTP(response, req)

		require.Equal(t, http.StatusOK, response.Code)

		body := response.Body.String()
		var quantityCafe int

		if body == "" {
			quantityCafe = 0
		} else {
			cafeResp := strings.Split(body, ",")
			quantityCafe = len(cafeResp)
		}

		assert.Equal(t, v.want, quantityCafe)
	}
}

func TestCafeSearch(t *testing.T) {
	handler := http.HandlerFunc(mainHandle)
	city := "moscow"

	requests := []struct {
		search    string
		wantCount int
	}{
		{"фасоль", 0},
		{"кофе", 2},
		{"вилка", 1},
	}

	for _, v := range requests {
		url := fmt.Sprintf("/cafes?city=%s&search=%s", city, v.search)

		req := httptest.NewRequest("GET", url, nil)
		responce := httptest.NewRecorder()
		handler.ServeHTTP(responce, req)

		require.Equal(t, http.StatusOK, responce.Code)

		body := responce.Body.String()
		var valSearchCafe int

		if body != "" {
			cafeSP := strings.Split(body, ", ")
			for _, val := range cafeSP {
				strLow := strings.ToLower(val)
				searchLow := strings.ToLower(v.search)

				if strings.Contains(strLow, searchLow) {
					valSearchCafe++
				}
			}
		}

		assert.Equal(t, v.wantCount, valSearchCafe)
	}
}
