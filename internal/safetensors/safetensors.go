package safetensors

import (
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

const MaxHeaderBytes int64 = 64 * 1024 * 1024

type tensorHeader struct {
	DType       string   `json:"dtype"`
	Shape       []int64  `json:"shape"`
	DataOffsets [2]int64 `json:"data_offsets"`
}

type Location struct {
	Path  string
	Shard int
	Begin int64
	End   int64
	DType string
	Shape []int64
}

func (l Location) Size() int64 { return l.End - l.Begin }

func ReadHeader(path string) (int64, map[string]tensorHeader, error) {
	file, err := os.Open(path)
	if err != nil {
		return 0, nil, err
	}
	defer file.Close()
	var raw [8]byte
	if _, err := io.ReadFull(file, raw[:]); err != nil {
		return 0, nil, fmt.Errorf("read safetensors header length from %s: %w", path, err)
	}
	length := int64(binary.LittleEndian.Uint64(raw[:]))
	if length <= 0 || length > MaxHeaderBytes {
		return 0, nil, fmt.Errorf("invalid safetensors header length in %s: %d", path, length)
	}
	payload := make([]byte, length)
	if _, err := io.ReadFull(file, payload); err != nil {
		return 0, nil, fmt.Errorf("truncated safetensors header in %s: %w", path, err)
	}
	var header map[string]tensorHeader
	if err := json.Unmarshal(payload, &header); err != nil {
		return 0, nil, fmt.Errorf("decode safetensors header in %s: %w", path, err)
	}
	return length, header, nil
}

func Map(paths []string) (map[string]Location, error) {
	result := make(map[string]Location)
	for index, path := range paths {
		length, header, err := ReadHeader(path)
		if err != nil {
			return nil, err
		}
		dataStart := length + 8
		for name, tensor := range header {
			if name == "__metadata__" {
				continue
			}
			if _, exists := result[name]; exists {
				return nil, fmt.Errorf("duplicate tensor name %q", name)
			}
			begin, end := tensor.DataOffsets[0], tensor.DataOffsets[1]
			if begin < 0 || end < begin {
				return nil, fmt.Errorf("invalid offsets for %q", name)
			}
			result[name] = Location{
				Path: path, Shard: index + 1, Begin: dataStart + begin, End: dataStart + end,
				DType: tensor.DType, Shape: append([]int64(nil), tensor.Shape...),
			}
		}
	}
	return result, nil
}

type Segment struct{ Begin, End int64 }

func Segments(begin, end, block int64) ([]Segment, error) {
	if begin < 0 || end < begin || block <= 0 {
		return nil, errors.New("invalid segment bounds")
	}
	var result []Segment
	for position := begin; position < end; {
		boundary := ((position / block) + 1) * block
		if boundary > end {
			boundary = end
		}
		result = append(result, Segment{position, boundary})
		position = boundary
	}
	return result, nil
}

func SHA256Region(path string, begin, end int64) (string, error) {
	if begin < 0 || end < begin {
		return "", errors.New("invalid hash region")
	}
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.CopyN(hash, io.NewSectionReader(file, begin, end-begin), end-begin); err != nil {
		return "", fmt.Errorf("hash region in %s: %w", path, err)
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func SameLayout(left, right Location) bool {
	if left.DType != right.DType || left.Size() != right.Size() || len(left.Shape) != len(right.Shape) {
		return false
	}
	for index := range left.Shape {
		if left.Shape[index] != right.Shape[index] {
			return false
		}
	}
	return true
}
