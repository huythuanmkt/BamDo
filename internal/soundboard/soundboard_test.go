package soundboard

import "testing"

func TestStoreSaveListDelete(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	// Minimal valid WAV header bytes
	wav := append([]byte("RIFF\x24\x00\x00\x00WAVEfmt "), make([]byte, 32)...)
	clip, err := st.Save("Airhorn", wav, "horn.wav")
	if err != nil {
		t.Fatal(err)
	}
	if clip.Ext != ".wav" || clip.Name != "Airhorn" {
		t.Fatalf("unexpected clip: %+v", clip)
	}
	if len(st.List()) != 1 {
		t.Fatalf("expected 1 clip, got %d", len(st.List()))
	}
	if err := st.Delete(clip.ID); err != nil {
		t.Fatal(err)
	}
	if len(st.List()) != 0 {
		t.Fatal("expected clip deleted")
	}
}
