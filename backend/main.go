package main

import (
	"fmt"

	"github.com/Knetic/govaluate"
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
	expr, err := govaluate.NewEvaluableExpression() //Слздаем выражения
	if err != nil {
		return "", err //Не валидное выражение
	}
	result, err := expr.Evaluate(nil)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%v", result), err

}

func main() {
	fmt.Println("Hello calculator")
}
