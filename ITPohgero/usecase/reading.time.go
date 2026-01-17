package usecase

import (
	"strconv"
	"strings"
)

func ReadingTime(content string) (string, error) {
	words := strings.Fields(content)
	numWords := len(words)
	timeInMinutes := float64(numWords) / 200.0

	if timeInMinutes >= 1.0 {
		minutes := int(timeInMinutes)
		seconds := int((timeInMinutes - float64(minutes)) * 60.0)
		timeString := "menit " + strconv.Itoa(minutes)
		if seconds > 0 {
			timeString = strconv.Itoa(minutes) + " menit " + strconv.Itoa(seconds) + " detik"
		}
		return "Waktu membaca: " + timeString, nil
	} else {
		return "Waktu membaca: kurang dari 1 menit", nil
	}
}
