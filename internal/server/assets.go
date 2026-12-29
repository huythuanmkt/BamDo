package server

import (
	"encoding/base64"
	"strings"
)

// IconsJS returns the embedded shared SVG icon catalog used by both the Phone PWA and PC Studio.
func IconsJS() string {
	data, err := webAssets.ReadFile("web/icons.js")
	if err != nil {
		return ""
	}
	return string(data)
}

// BoardCSS returns the embedded StatHop-style Page 1 Overview Board stylesheet.
func BoardCSS() string {
	data, err := webAssets.ReadFile("web/board.css")
	if err != nil {
		return ""
	}
	return string(data)
}

// BoardJS returns the embedded StatHop-style Page 1 Overview Board renderer.
func BoardJS() string {
	data, err := webAssets.ReadFile("web/board.js")
	if err != nil {
		return ""
	}
	return string(data)
}

// DeckCSS returns the Phone PWA tile styles so PC Studio's Device Preview renders identically.
func DeckCSS() string {
	data, err := webAssets.ReadFile("web/deck.css")
	if err != nil {
		return ""
	}
	return string(data)
}

// FontsCSSInline returns @font-face rules for Google Sans with embedded base64 WOFF2 data
// so WebView2's NavigateToString (about:blank) renders Google Sans 100% offline.
func FontsCSSInline() string {
	cssBytes, err := webAssets.ReadFile("web/fonts.css")
	if err != nil {
		return ""
	}
	css := string(cssBytes)
	for _, name := range []string{"google-sans-vi.woff2", "google-sans-latin-ext.woff2", "google-sans-latin.woff2"} {
		raw, err := webAssets.ReadFile("web/fonts/" + name)
		if err != nil {
			continue
		}
		dataURI := "data:font/woff2;base64," + base64.StdEncoding.EncodeToString(raw)
		css = strings.ReplaceAll(css, "/fonts/"+name, dataURI)
	}
	return css
}
