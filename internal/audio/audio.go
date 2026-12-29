package audio

// AppSession represents a single Windows application's audio mixer channel.
type AppSession struct {
	Name   string `json:"name"`
	PID    uint32 `json:"pid"`
	Volume int    `json:"volume"`
	Muted  bool   `json:"muted"`
}

// OutputDevice represents an active Windows audio playback device (Speakers, Headphones, etc.).
type OutputDevice struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Default bool   `json:"default"`
}

func ClampPercent(v int) int {
	if v < 0 {
		return 0
	}
	if v > 100 {
		return 100
	}
	return v
}
