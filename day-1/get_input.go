package main

import (
	"fmt"
	"io"
	"net/http"
)

func getInput(url string) ([]byte, error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, fmt.Errorf("error retrieving the input data: %v", err)
	}
	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, fmt.Errorf("error retrieving the input data: %v", err)
	}

	return data, nil
}

func convertInput(data []byte) []string {
	stringData := make([]string, len(data))

	for i, b := range data {
		stringData[i] = string(b)
	}
	return stringData
}
