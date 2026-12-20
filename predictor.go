package main

import "math"

// PredictNextBandwidth memprediksi bandwidth menggunakan Simple Moving Average (3 data terakhir)
func PredictNextBandwidth(history []int) int {
	if len(history) < 3 {
		return history[len(history)-1]
	}

	// Ambil 3 data terakhir
	lastThree := history[len(history)-3:]
	sum := 0
	for _, val := range lastThree {
		sum += val
	}

	prediksi := float64(sum) / float64(len(lastThree))
	return int(math.Round(prediksi))
}