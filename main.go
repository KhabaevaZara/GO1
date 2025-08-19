package main

import (
	"fmt"
	"github.com/Knetic/govaluate"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"net/http"
)

type Calculation struct {
	ID         string `json:"id"`
	Expression string `json:"expression"`
	Result     string `json:"result"`
}

// Запрос на вычисление
type CalculationRequest struct {
	Expression string `json:"expression"`
}

var calculation = []Calculation{}

func calculateExpression(expression string) (string, error) {
	expr, err := govaluate.NewEvaluableExpression(expression) //Слздаем выражения
	if err != nil {
		return "", err //Не валидное выражение
	}
	result, err := expr.Evaluate(nil)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%v", result), err

}

func getCalculation(c echo.Context) error {
	return c.JSON(http.StatusOK, calculation)
}

func postCalculation(c echo.Context) error {
	var req CalculationRequest
	err := c.Bind(&req); err != nil {
		return  c.JSON(http.StatusBadRequest , map[string]string{"error": "Invalid request"})

	}
}

func main() {
	e := echo.New()

	e.Use(middleware.CORS())
	e.Use(middleware.Logger())

	e.GET("/calculations", getCalculation)

	e.Start("localhost:8080")
}
