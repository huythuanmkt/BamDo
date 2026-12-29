package telemetry

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// WeatherState holds current weather conditions for the user's configured location.
type WeatherState struct {
	OK       bool    `json:"ok"`
	City     string  `json:"city,omitempty"`
	Temp     float64 `json:"temp"`
	High     float64 `json:"high"`
	Low      float64 `json:"low"`
	Humidity int     `json:"humidity"`
	WindKmh  float64 `json:"windKmh"`
	UV       float64 `json:"uv"`
	Unit     string  `json:"unit"` // "C" or "F"
	Code     int     `json:"code"`
	Icon     string  `json:"icon,omitempty"` // sun, cloud-sun, cloud, fog, rain, storm, snow
	DescVi   string  `json:"descVi,omitempty"`
	DescEn   string  `json:"descEn,omitempty"`
	Updated  int64   `json:"updated,omitempty"`
}

// LocationResult is returned when searching for a city via Open-Meteo geocoding.
type LocationResult struct {
	Name    string  `json:"name"`
	Admin   string  `json:"admin,omitempty"`
	Country string  `json:"country,omitempty"`
	Lat     float64 `json:"lat"`
	Lon     float64 `json:"lon"`
}

type weatherFetcher struct {
	client *http.Client

	mu       sync.Mutex
	city     string
	lat      float64
	lon      float64
	unit     string
	state    WeatherState
	lastTry  time.Time
	fetching bool
}

func newWeatherFetcher(city string, lat, lon float64, unit string) *weatherFetcher {
	if unit != "F" {
		unit = "C"
	}
	return &weatherFetcher{
		client: &http.Client{Timeout: 6 * time.Second},
		city:   city,
		lat:    lat,
		lon:    lon,
		unit:   unit,
		state:  WeatherState{City: city, Unit: unit},
	}
}

func (w *weatherFetcher) configure(city string, lat, lon float64, unit string) {
	if unit != "F" {
		unit = "C"
	}
	w.mu.Lock()
	changed := w.city != city || w.lat != lat || w.lon != lon || w.unit != unit
	w.city = city
	w.lat = lat
	w.lon = lon
	w.unit = unit
	if changed {
		w.state.City = city
		w.state.Unit = unit
		w.lastTry = time.Time{}
	}
	w.mu.Unlock()
}

func (w *weatherFetcher) current() WeatherState {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.state
}

// maybeRefresh triggers a non-blocking refresh when cached weather is stale (10 min).
func (w *weatherFetcher) maybeRefresh(force bool, onUpdate func()) {
	w.mu.Lock()
	ttl := 10 * time.Minute
	if !w.state.OK {
		ttl = 45 * time.Second
	}
	if w.fetching || (!force && !w.lastTry.IsZero() && time.Since(w.lastTry) < ttl) {
		w.mu.Unlock()
		return
	}
	w.fetching = true
	w.lastTry = time.Now()
	city, lat, lon, unit := w.city, w.lat, w.lon, w.unit
	w.mu.Unlock()

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 7*time.Second)
		defer cancel()
		next, err := fetchOpenMeteo(ctx, w.client, city, lat, lon, unit)
		w.mu.Lock()
		w.fetching = false
		if err == nil {
			w.state = next
		}
		w.mu.Unlock()
		if err == nil && onUpdate != nil {
			onUpdate()
		}
	}()
}

func fetchOpenMeteo(ctx context.Context, client *http.Client, city string, lat, lon float64, unit string) (WeatherState, error) {
	tempUnit := "celsius"
	if unit == "F" {
		tempUnit = "fahrenheit"
	}
	endpoint := fmt.Sprintf(
		"https://api.open-meteo.com/v1/forecast?latitude=%.4f&longitude=%.4f&current=temperature_2m,relative_humidity_2m,weather_code,wind_speed_10m&daily=temperature_2m_max,temperature_2m_min,uv_index_max&temperature_unit=%s&forecast_days=1&timezone=auto",
		lat, lon, tempUnit,
	)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return WeatherState{}, err
	}
	req.Header.Set("User-Agent", "DeckHop/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return WeatherState{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return WeatherState{}, fmt.Errorf("open-meteo HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	if err != nil {
		return WeatherState{}, err
	}
	var parsed struct {
		Current struct {
			Temp     float64 `json:"temperature_2m"`
			Humidity int     `json:"relative_humidity_2m"`
			Code     int     `json:"weather_code"`
			Wind     float64 `json:"wind_speed_10m"`
		} `json:"current"`
		Daily struct {
			Max []float64 `json:"temperature_2m_max"`
			Min []float64 `json:"temperature_2m_min"`
			UV  []float64 `json:"uv_index_max"`
		} `json:"daily"`
	}
	if err := json.Unmarshal(body, &parsed); err != nil {
		return WeatherState{}, err
	}
	high := parsed.Current.Temp
	low := parsed.Current.Temp
	var uv float64
	if len(parsed.Daily.Max) > 0 {
		high = parsed.Daily.Max[0]
	}
	if len(parsed.Daily.Min) > 0 {
		low = parsed.Daily.Min[0]
	}
	if len(parsed.Daily.UV) > 0 {
		uv = math.Round(parsed.Daily.UV[0]*10) / 10
	}
	icon, vi, en := describeWMO(parsed.Current.Code)
	return WeatherState{
		OK:       true,
		City:     city,
		Temp:     math.Round(parsed.Current.Temp*10) / 10,
		High:     math.Round(high*10) / 10,
		Low:      math.Round(low*10) / 10,
		Humidity: parsed.Current.Humidity,
		WindKmh:  math.Round(parsed.Current.Wind),
		UV:       uv,
		Unit:     unit,
		Code:     parsed.Current.Code,
		Icon:     icon,
		DescVi:   vi,
		DescEn:   en,
		Updated:  time.Now().UnixMilli(),
	}, nil
}

// SearchLocations finds cities by name using Open-Meteo's free geocoding API.
func SearchLocations(ctx context.Context, query string) ([]LocationResult, error) {
	query = strings.TrimSpace(query)
	if len(query) < 2 {
		return nil, errors.New("nhập ít nhất 2 ký tự tên thành phố")
	}
	endpoint := "https://geocoding-api.open-meteo.com/v1/search?count=6&language=vi&format=json&name=" + url.QueryEscape(query)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 6 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("geocoding HTTP %d", resp.StatusCode)
	}
	var parsed struct {
		Results []struct {
			Name    string  `json:"name"`
			Admin1  string  `json:"admin1"`
			Country string  `json:"country"`
			Lat     float64 `json:"latitude"`
			Lon     float64 `json:"longitude"`
		} `json:"results"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&parsed); err != nil {
		return nil, err
	}
	out := make([]LocationResult, 0, len(parsed.Results))
	for _, r := range parsed.Results {
		out = append(out, LocationResult{
			Name:    r.Name,
			Admin:   r.Admin1,
			Country: r.Country,
			Lat:     r.Lat,
			Lon:     r.Lon,
		})
	}
	return out, nil
}

// DetectLocationByIP resolves approximate city and coordinates using public IP geolocation.
func DetectLocationByIP(ctx context.Context) (LocationResult, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://ipwho.is/", nil)
	if err != nil {
		return LocationResult{}, err
	}
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return LocationResult{}, err
	}
	defer resp.Body.Close()
	var parsed struct {
		Success bool    `json:"success"`
		City    string  `json:"city"`
		Region  string  `json:"region"`
		Country string  `json:"country"`
		Lat     float64 `json:"latitude"`
		Lon     float64 `json:"longitude"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 32<<10)).Decode(&parsed); err != nil {
		return LocationResult{}, err
	}
	if !parsed.Success || parsed.City == "" {
		return LocationResult{}, errors.New("không thể tự xác định vị trí")
	}
	return LocationResult{
		Name:    parsed.City,
		Admin:   parsed.Region,
		Country: parsed.Country,
		Lat:     parsed.Lat,
		Lon:     parsed.Lon,
	}, nil
}

func describeWMO(code int) (icon, vi, en string) {
	switch {
	case code == 0:
		return "sun", "Trời quang", "Clear"
	case code == 1 || code == 2:
		return "cloud-sun", "Ít mây", "Partly cloudy"
	case code == 3:
		return "cloud", "Nhiều mây", "Overcast"
	case code == 45 || code == 48:
		return "fog", "Sương mù", "Fog"
	case code >= 51 && code <= 57:
		return "rain", "Mưa phùn", "Drizzle"
	case (code >= 61 && code <= 67) || (code >= 80 && code <= 82):
		return "rain", "Có mưa", "Rain"
	case (code >= 71 && code <= 77) || code == 85 || code == 86:
		return "snow", "Có tuyết", "Snow"
	case code >= 95:
		return "storm", "Dông sét", "Thunderstorm"
	default:
		return "cloud", "Ổn định", "Fair"
	}
}
