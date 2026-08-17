package tarindex

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"testing"
)

func TestProbeSizeSortBreaksTiesByName(t *testing.T) {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, name := range []string{"z.txt", "a.txt"} {
		if err := tw.WriteHeader(&tar.Header{Name: name, Mode: 0644, Size: 1, Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		if _, err := tw.Write([]byte("x")); err != nil {
			t.Fatal(err)
		}
	}
	if err := tw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}

	svc := NewService()
	summary, err := svc.Create(bytes.NewReader(buf.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	resp, err := svc.Search(summary.ID, Filters{Sort: "size"})
	if err != nil {
		t.Fatal(err)
	}
	if len(resp.Items) != 2 || resp.Items[0].Name != "a.txt" || resp.Items[1].Name != "z.txt" {
		t.Fatalf("size sort returned %#v", resp.Items)
	}
}
