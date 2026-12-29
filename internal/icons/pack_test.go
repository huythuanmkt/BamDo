package icons

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestImportListReadDeletePack(t *testing.T) {
	st, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	mf, _ := zw.Create("demo.sdIconPack/manifest.json")
	_, _ = mf.Write([]byte(`{"Name":"Fluent Demo Pack"}`))
	f1, _ := zw.Create("demo.sdIconPack/icons/camera.png")
	_, _ = f1.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a, 0x00, 0x00})
	_ = zw.Close()

	pack, err := st.ImportPack("demo.sdIconPack", buf.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	if pack.Name != "Fluent Demo Pack" || pack.Count != 1 || pack.Icons[0] != "camera.png" {
		t.Fatalf("unexpected pack: %+v", pack)
	}
	if len(st.ListPacks()) != 1 {
		t.Fatal("expected 1 pack listed")
	}
	data, ct, err := st.ReadPackIcon(pack.ID, "camera.png")
	if err != nil || ct != "image/png" || len(data) == 0 {
		t.Fatalf("ReadPackIcon failed: err=%v ct=%q len=%d", err, ct, len(data))
	}
	if err := st.DeletePack(pack.ID); err != nil {
		t.Fatal(err)
	}
	if len(st.ListPacks()) != 0 {
		t.Fatal("expected pack deleted")
	}
}
