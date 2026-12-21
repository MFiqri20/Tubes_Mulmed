package main

// PredictNextBandwidth: memprediksi 1 detik ke depan dengan ekstrapolasi tren
func PredictNextBandwidth(history []int) int {
	n := len(history)
	if n == 0 {
		return 1
	}
	if n == 1 {
		return history[0]
	}
	if n == 2 {
		// slope dari 2 data
		slope := history[1] - history[0]
		pred := history[1] + slope
		if pred < 1 {
			pred = 1
		}
		if pred > 10 {
			pred = 10
		}
		return pred
	}

	slopePred := float64(3*history[n-1]-history[n-3]) / 2.0
	pred := int(slopePred + 0.5) // pembulatan manual ke atas untuk positif

	if pred < 1 {
		pred = 1
	}
	if pred > 10 {
		pred = 10
	}
	return pred
}
