package safetensors

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func fixture(t *testing.T, tensors map[string][]byte) string {
	t.Helper()
	header := make(map[string]tensorHeader)
	var payload []byte
	for name, value := range tensors {
		begin := int64(len(payload))
		payload = append(payload, value...)
		header[name] = tensorHeader{DType: "U8", Shape: []int64{int64(len(value))}, DataOffsets: [2]int64{begin, int64(len(payload))}}
	}
	encoded, err := json.Marshal(header)
	if err != nil {
		t.Fatal(err)
	}
	for len(encoded)%8 != 0 {
		encoded = append(encoded, ' ')
	}
	var length [8]byte
	binary.LittleEndian.PutUint64(length[:], uint64(len(encoded)))
	path := filepath.Join(t.TempDir(), "model.safetensors")
	if err := os.WriteFile(path, append(append(length[:], encoded...), payload...), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestMapAndHash(t *testing.T) {
	path := fixture(t, map[string][]byte{"a": []byte("abc"), "b": []byte("defg")})
	locations, err := Map([]string{path})
	if err != nil {
		t.Fatal(err)
	}
	if locations["a"].Size() != 3 || !reflect.DeepEqual(locations["b"].Shape, []int64{4}) {
		t.Fatalf("unexpected locations %#v", locations)
	}
	hash, err := SHA256Region(path, locations["a"].Begin, locations["a"].End)
	if err != nil {
		t.Fatal(err)
	}
	if hash != "ba7816bf8f01cfea414140de5dae2223b00361a396177a9cb410ff61f20015ad" {
		t.Fatalf("unexpected hash %s", hash)
	}
}

func TestSegmentsUseGlobalBoundaries(t *testing.T) {
	segments, err := Segments(3, 20, 8)
	if err != nil {
		t.Fatal(err)
	}
	want := []Segment{{3, 8}, {8, 16}, {16, 20}}
	if !reflect.DeepEqual(segments, want) {
		t.Fatalf("got %#v, want %#v", segments, want)
	}
}
