package server

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"strings"
	"time"

	"github.com/skip2/go-qrcode"
)

const (
	PairingLifetime   = 2 * time.Minute
	MaxTypedCodeTries = 5
	SessionLifetime   = 24 * time.Hour
)

// PairingInfo describes an active single-use QR + 6-digit pairing code.
type PairingInfo struct {
	Token      string    `json:"-"`
	Digits     string    `json:"digits"`     // "123 456"
	RawDigits  string    `json:"-"`          // "123456"
	URL        string    `json:"url"`        // http://192.168.1.5:47880/?pair=...
	Address    string    `json:"address"`    // 192.168.1.5:47880
	Access     string    `json:"access"`     // "full" or "view"
	Expires    time.Time `json:"expires"`
	QRDataURL  string    `json:"qrDataUrl"`  // data:image/png;base64,...
	WrongTries int       `json:"wrongTries"`
}

func newPairing(address, access string, now time.Time) (*PairingInfo, error) {
	var raw [16]byte
	if _, err := rand.Read(raw[:]); err != nil {
		return nil, err
	}
	token := base64.RawURLEncoding.EncodeToString(raw[:])

	var numBytes [4]byte
	if _, err := rand.Read(numBytes[:]); err != nil {
		return nil, err
	}
	n := binary.BigEndian.Uint32(numBytes[:]) % 1000000
	rawDigits := fmt.Sprintf("%06d", n)
	formatted := rawDigits[:3] + " " + rawDigits[3:]

	pairURL := fmt.Sprintf("http://%s/?pair=%s", address, token)
	png, err := qrcode.Encode(pairURL, qrcode.Medium, 260)
	if err != nil {
		return nil, err
	}
	return &PairingInfo{
		Token:     token,
		Digits:    formatted,
		RawDigits: rawDigits,
		URL:       pairURL,
		Address:   address,
		Access:    normalizeAccess(access),
		Expires:   now.Add(PairingLifetime),
		QRDataURL: "data:image/png;base64," + base64.StdEncoding.EncodeToString(png),
	}, nil
}

func normalizeDigits(input string) string {
	var b strings.Builder
	for _, r := range input {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func randomToken(size int) string {
	b := make([]byte, size)
	_, _ = rand.Read(b)
	return base64.RawURLEncoding.EncodeToString(b)
}
