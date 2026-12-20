package main

import "fmt"

// Struct untuk menyimpan hasil evaluasi (pengganti Dictionary di Python)
type SimulationStats struct {
	BufferingCount    int
	BufferingDuration int
	AvgQuality        string
}

func PrintComparison(reactiveStats SimulationStats, predictiveStats SimulationStats) {
	fmt.Println("\n" + "============================================================")
	fmt.Println("                 LAPORAN EVALUASI AKHIR")
	fmt.Println("============================================================")
	fmt.Printf("%-25s | %-15s | %-15s\n", "Parameter", "ABR Biasa", "Prediktif (Kami)")
	fmt.Println("------------------------------------------------------------")
	fmt.Printf("%-25s | %-15d | %-15d\n", "Total LOADING (kali)", reactiveStats.BufferingCount, predictiveStats.BufferingCount)
	fmt.Printf("%-25s | %-15d | %-15d\n", "Durasi LOADING (detik)", reactiveStats.BufferingDuration, predictiveStats.BufferingDuration)
	fmt.Printf("%-25s | %-15s | %-15s\n", "Rata-rata Kualitas", reactiveStats.AvgQuality, predictiveStats.AvgQuality)
	fmt.Println("============================================================")

	if predictiveStats.BufferingCount < reactiveStats.BufferingCount {
		fmt.Println("KESIMPULAN: Sistem Prediktif BERHASIL mencegah buffering lebih baik!")
	} else if predictiveStats.BufferingCount == reactiveStats.BufferingCount {
		fmt.Println("KESIMPULAN: Performa kedua sistem sama pada skenario ini.")
	} else {
		fmt.Println("KESIMPULAN: Sistem Prediktif gagal pada skenario ini.")
	}
	fmt.Println("============================================================\n")
}