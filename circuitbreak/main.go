package main

import (
	"errors"
	"fmt"
	"math/rand"
	"time"

	"github.com/sony/gobreaker"
)

var cb *gobreaker.CircuitBreaker

func main() {
	for i := 0; i < 10; i++ {
		frete, err := GetFrete(100)

		if err != nil {
			println("Erro:", err.Error())
			continue
		}

		println("Frete:", frete)
		time.Sleep(300 * time.Millisecond)
	}
}

func init() {
	settings := gobreaker.Settings{
		Name:        "frete-api",
		MaxRequests: 2, // requests permitidas em HALF-OPEN
		Interval:    60 * time.Second, // janela de métricas
		Timeout:     10 * time.Second, // tempo aberto antes de tentar HALF-OPEN

		ReadyToTrip: func(counts gobreaker.Counts) bool {
			// abre o circuito se falhar 50% com pelo menos 5 requests
			return counts.Requests >= 5 &&
				float64(counts.TotalFailures)/float64(counts.Requests) >= 0.5
		},
	}

	cb = gobreaker.NewCircuitBreaker(settings)
}

func GetFrete(valor float64) (float64, error) {
	result, err := cb.Execute(func() (interface{}, error) {
		// Simula chamada HTTP externa
		result, err := mockService()
		if err != nil {
			fmt.Println(result)
			
			return nil, err
		}
		time.Sleep(800 * time.Millisecond)

		// simulando a falha
		return nil, errors.New("API externa indisponível")
	})

	if err != nil {
		return valor * 0.15, nil 
	}

	return result.(float64), nil
}

func mockService() (string, error) {
	if rand.Intn(100) > 90 {
		return "success", nil
	}

	return "", errors.New("error trying to process request")
}
