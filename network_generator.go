package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

// GenerateBandwidth menghasilkan slice (array) bandwidth berdasarkan skenario
func GenerateBandwidth(scenario int, duration int) []int {
	var bandwidthList []int

	if scenario == 1 {
		for i := 0; i < duration; i++ {
			bandwidthList = append(bandwidthList, 8)
		}
	} else if scenario == 2 {
		for i := 0; i < duration; i++ {
			if i < duration/2 {
				bandwidthList = append(bandwidthList, 8)
			} else {
				bandwidthList = append(bandwidthList, 1)
			}
		}
	} else if scenario == 3 {
		polaFluktuatif := []int{7, 8, 2, 1, 4, 8, 3, 9, 2, 5}
		for i := 0; i < duration; i++ {
			bandwidthList = append(bandwidthList, polaFluktuatif[i%len(polaFluktuatif)])
		}
	} else if scenario == 4 {
		fmt.Println("\nMasukkan array bandwidth (pisahkan dengan koma, contoh: 8,8,2,1,1):")
		reader := bufio.NewReader(os.Stdin)
		userInput, _ := reader.ReadString('\n')
		userInput = strings.TrimSpace(userInput)
		
		parts := strings.Split(userInput, ",")
		for _, part := range parts {
			val, err := strconv.Atoi(strings.TrimSpace(part))
			if err == nil {
				bandwidthList = append(bandwidthList, val)
			}
		}

		// Sesuaikan dengan durasi
		if len(bandwidthList) > duration {
			bandwidthList = bandwidthList[:duration]
		}
		// Jika kurang, isi dengan angka terakhir
		for len(bandwidthList) < duration {
			bandwidthList = append(bandwidthList, bandwidthList[len(bandwidthList)-1])
		}
	}

	return bandwidthList
}