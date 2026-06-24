package compression

import (
	"github.com/klauspost/compress/zstd"
)

const (
	// TypeZstd identifies zstd-compressed chunks.
	TypeZstd = "zstd"
)

var (
	encoder, _ = zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedDefault))
	decoder, _ = zstd.NewReader(nil)
)

// Compress compresses data with zstd.
func Compress(data []byte) ([]byte, error) {
	return encoder.EncodeAll(data, nil), nil
}

// Decompress decompresses zstd-compressed data.
func Decompress(data []byte) ([]byte, error) {
	return decoder.DecodeAll(data, nil)
}

// CompressIfSmaller compresses data and returns the compressed slice only if
// it is actually smaller. The returned bool is true when compression was used.
func CompressIfSmaller(data []byte) ([]byte, bool, error) {
	compressed := encoder.EncodeAll(data, nil)
	if len(compressed) < len(data) {
		return compressed, true, nil
	}
	return data, false, nil
}
