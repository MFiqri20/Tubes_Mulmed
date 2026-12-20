package main

// Kualitas memetakan resolusi (dengan label H.264) ke kebutuhan bitrate
var Kualitas = map[string]int{
	"1080p (H.264)": 8,
	"720p (H.264)":  5,
	"480p (H.264)":  2,
	"360p (H.264)":  1,
}

func GetReactiveQuality(currentBandwidth int) string {
	if currentBandwidth >= 8 {
		return "1080p (H.264)"
	} else if currentBandwidth >= 5 {
		return "720p (H.264)"
	} else if currentBandwidth >= 2 {
		return "480p (H.264)"
	}
	return "360p (H.264)"
}

func GetPredictiveQuality(currentBandwidth int, predictedBandwidth int) string {
	// Ambil nilai minimum antara bandwidth saat ini dan prediksi
	safeBandwidth := currentBandwidth
	if predictedBandwidth < safeBandwidth {
		safeBandwidth = predictedBandwidth
	}

	if safeBandwidth >= 8 {
		return "1080p (H.264)"
	} else if safeBandwidth >= 5 {
		return "720p (H.264)"
	} else if safeBandwidth >= 2 {
		return "480p (H.264)"
	}
	return "360p (H.264)"
}