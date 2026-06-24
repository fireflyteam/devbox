package compression

import (
	"bytes"
	"crypto/rand"
	"testing"
)

func TestCompressDecompress(t *testing.T) {
	original := bytes.Repeat([]byte("hello world "), 1000)

	compressed, err := Compress(original)
	if err != nil {
		t.Fatalf("compress failed: %v", err)
	}
	if len(compressed) >= len(original) {
		t.Fatalf("compression did not reduce size: %d >= %d", len(compressed), len(original))
	}

	decompressed, err := Decompress(compressed)
	if err != nil {
		t.Fatalf("decompress failed: %v", err)
	}
	if !bytes.Equal(decompressed, original) {
		t.Fatalf("decompressed data does not match original")
	}
}

func TestCompressIfSmaller(t *testing.T) {
	// Highly compressible data should be compressed.
	compressible := bytes.Repeat([]byte("a"), 10000)
	data, used, err := CompressIfSmaller(compressible)
	if err != nil {
		t.Fatalf("CompressIfSmaller failed: %v", err)
	}
	if !used {
		t.Fatalf("expected compression to be used")
	}
	if len(data) >= len(compressible) {
		t.Fatalf("compressed size not smaller")
	}

	// Random data should fall back to raw.
	incompressible := make([]byte, 100000)
	if _, err := rand.Read(incompressible); err != nil {
		t.Fatalf("failed to generate random data: %v", err)
	}
	data, used, err = CompressIfSmaller(incompressible)
	if err != nil {
		t.Fatalf("CompressIfSmaller failed: %v", err)
	}
	if used {
		t.Fatalf("expected compression to be skipped for random data")
	}
	if !bytes.Equal(data, incompressible) {
		t.Fatalf("raw fallback returned different data")
	}
}
