package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func RunSimulation(mode string, bandwidthData []int) SimulationStats {
	var history []int
	buffer := 2
	bufferingCount := 0
	bufferingDuration := 0
	var qualityHistory []int
	previousQuality := ""

	fmt.Printf("\n===========================================================================\n")
	fmt.Printf("MODE: %s\n", mode)
	fmt.Printf("===========================================================================\n")
	fmt.Printf("%-5s | %-3s | %-8s | %-15s | %-15s | %-10s\n", "Detik", "Bw", "Prediksi", "Kualitas", "Buffer", "Status")
	fmt.Println("---------------------------------------------------------------------------")

	for i, currentBw := range bandwidthData {
		history = append(history, currentBw)
		prediction := PredictNextBandwidth(history)

		var quality string
		predDisplay := "-"

		if mode == "ABR BIASA (REAKTIF)" {
			quality = GetReactiveQuality(currentBw)
		} else {
			quality = GetPredictiveQuality(currentBw, prediction)
			predDisplay = strconv.Itoa(prediction)
		}

		qualityHistory = append(qualityHistory, Kualitas[quality])
		
		var isBuffering bool
		buffer, isBuffering = SimulateBuffer(currentBw, quality, previousQuality, buffer)

		var status string
		var bufferDisplay string

		if isBuffering {
			bufferingCount++
			bufferingDuration++
			status = "LOADING!"
			bufferDisplay = "[      ]"
		} else {
			status = "Streaming"
			bar := strings.Repeat("█", buffer)
			bufferDisplay = fmt.Sprintf("[%-5s] %ds", bar, buffer)
		}

		fmt.Printf("%-5d | %-3d | %-8s | %-15s | %-15s | %-10s\n", i+1, currentBw, predDisplay, quality, bufferDisplay, status)
		
		previousQuality = quality // Simpan untuk efek lag
	}

	// Hitung rata-rata kualitas
	totalQuality := 0
	for _, q := range qualityHistory {
		totalQuality += q
	}
	avgQ := float64(totalQuality) / float64(len(qualityHistory))

	var avgQuality string
	if avgQ >= 7 {
		avgQuality = "1080p"
	} else if avgQ >= 4 {
		avgQuality = "720p"
	} else if avgQ >= 1.5 {
		avgQuality = "480p"
	} else {
		avgQuality = "360p"
	}

	return SimulationStats{
		BufferingCount:    bufferingCount,
		BufferingDuration: bufferingDuration,
		AvgQuality:        avgQuality,
	}
}

func main() {
	fmt.Println("============================================================")
	fmt.Println("          SIMULASI LIVE STREAMING SEPAK BOLA (GOLANG)")
	fmt.Println("============================================================")
	fmt.Println("Pilih skenario jaringan (Array 1-10):")
	fmt.Println("1. Jaringan Stabil")
	fmt.Println("2. Jaringan Drop Mendadak (Ekstrem)")
	fmt.Println("3. Jaringan Fluktuatif")
	fmt.Println("4. Uji Coba Array Manual (Ketik Sendiri)")

	reader := bufio.NewReader(os.Stdin)

	fmt.Print("Pilih (1-4): ")
	inputPilihan, _ := reader.ReadString('\n')
	pilihan, err := strconv.Atoi(strings.TrimSpace(inputPilihan))
	if err != nil {
		fmt.Println("Input harus berupa angka!")
		return
	}

	fmt.Print("Berapa detik simulasi? (contoh 15): ")
	inputDurasi, _ := reader.ReadString('\n')
	durasi, err := strconv.Atoi(strings.TrimSpace(inputDurasi))
	if err != nil {
		fmt.Println("Input harus berupa angka!")
		return
	}

	bandwidthData := GenerateBandwidth(pilihan, durasi)
	
	resultReactive := RunSimulation("ABR BIASA (REAKTIF)", bandwidthData)
	resultPredictive := RunSimulation("SISTEM PREDIKTIF (USULAN)", bandwidthData)
	
	PrintComparison(resultReactive, resultPredictive)
}