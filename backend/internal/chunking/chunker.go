package chunking

import (
	"crypto/sha256"
	"encoding/hex"
	"io"

	"github.com/restic/chunker"
)

const (
	// Target average chunk size = 1MB (2^20 bytes).
	averageBits = 20
	minChunkSize = 256 * 1024
	maxChunkSize = 4 * 1024 * 1024
)

// Chunk represents a single content-defined chunk.
type Chunk struct {
	Hash string
	Data []byte
	Size int64
}

// Split divides a reader into content-defined chunks.
func Split(r io.Reader) ([]Chunk, error) {
	pol, err := chunker.RandomPolynomial()
	if err != nil {
		return nil, err
	}

	c := chunker.NewWithBoundaries(r, pol, minChunkSize, maxChunkSize)
	c.SetAverageBits(averageBits)

	var chunks []Chunk
	buf := make([]byte, maxChunkSize)

	for {
		chunk, err := c.Next(buf)
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		data := make([]byte, chunk.Length)
		copy(data, chunk.Data)

		hash := sha256.Sum256(data)
		chunks = append(chunks, Chunk{
			Hash: hex.EncodeToString(hash[:]),
			Data: data,
			Size: int64(chunk.Length),
		})
	}

	return chunks, nil
}

// Assemble reassembles a file from chunks in the given order.
func Assemble(chunks [][]byte, w io.Writer) error {
	for _, data := range chunks {
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	return nil
}
