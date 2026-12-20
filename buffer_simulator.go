package main

// SimulateBuffer mengembalikan nilai buffer terbaru dan status buffering (bool)
func SimulateBuffer(bandwidth int, currentQuality string, previousQuality string, currentBuffer int) (int, bool) {
	playingQuality := currentQuality
	if previousQuality != "" {
		playingQuality = previousQuality // Efek Lag
	}

	bitrateNeeded := Kualitas[playingQuality]

	if bandwidth > bitrateNeeded {
		currentBuffer += 1 // Buffer terisi
	} else if bandwidth == bitrateNeeded {
		currentBuffer += 0 // Stagnan
	} else {
		// Bandwidth kurang -> Buffer terkuras
		kekurangan := bitrateNeeded - bandwidth
		currentBuffer -= kekurangan
	}

	isBuffering := false
	if currentBuffer <= 0 {
		currentBuffer = 0
		isBuffering = true
	}

	// Batas maksimal buffer 5 detik
	if currentBuffer > 5 {
		currentBuffer = 5
	}

	return currentBuffer, isBuffering
}