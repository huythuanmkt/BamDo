package icons

import (
	"bytes"
	"testing"
)

func TestSaveAndReadPNG(t *testing.T) {
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	pngHeader := []byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00, 0x00, 0x0d}
	id, err := store.Save(pngHeader, "image/png")
	if err != nil {
		t.Fatalf("save png failed: %v", err)
	}
	got, ct, err := store.Read(id)
	if err != nil {
		t.Fatalf("read png failed: %v", err)
	}
	if ct != "image/png" || !bytes.Equal(got, pngHeader) {
		t.Fatalf("unexpected read result: ct=%s len=%d", ct, len(got))
	}
	if _, err := store.Save([]byte("<script>alert(1)</script>"), "text/html"); err == nil {
		t.Fatal("expected non-image payload to be rejected")
	}
	if _, _, err := store.Read("../secret.png"); err == nil {
		t.Fatal("expected path traversal id to be rejected")
	}
}
