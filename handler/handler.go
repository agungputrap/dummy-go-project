package handler

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
)

// RegisterRoutes attaches all handlers to the Echo instance.
func RegisterRoutes(e *echo.Echo) {
	e.GET("/health", HealthCheck)
	e.GET("/add", Add)
	e.GET("/multiply", Multiply)
}

// HealthCheck godoc
// GET /health
// Returns a simple health status.
func HealthCheck(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]string{
		"status": "ok",
	})
}

// Add godoc
// GET /add?a=N&b=M
// Returns the sum of two integers provided as query parameters.
func Add(c echo.Context) error {
	aStr := c.QueryParam("a")
	bStr := c.QueryParam("b")

	if aStr == "" || bStr == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "query params 'a' and 'b' are required",
		})
	}

	a, err := strconv.Atoi(aStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "'a' must be a valid integer",
		})
	}

	b, err := strconv.Atoi(bStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "'b' must be a valid integer",
		})
	}

	return c.JSON(http.StatusOK, map[string]int{
		"result": a + b,
	})
}

// Multiply godoc
// GET /multiply?a=N&b=M
// Returns the product of two integers provided as query parameters.
func Multiply(c echo.Context) error {
	aStr := c.QueryParam("a")
	bStr := c.QueryParam("b")

	if aStr == "" || bStr == "" {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "query params 'a' and 'b' are required",
		})
	}

	a, err := strconv.Atoi(aStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "'a' must be a valid integer",
		})
	}

	b, err := strconv.Atoi(bStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"error": "'b' must be a valid integer",
		})
	}

	return c.JSON(http.StatusOK, map[string]int{
		"result": a * b,
	})
}
