package bookings

import (
	"bytes"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	"classlab/api/internal/httpx"
)

// Add per-type fields here instead of branching on the type elsewhere.
type typeSpec struct {
	participantsRequired bool
	detailFields         []string
}

var typeSpecs = map[string]typeSpec{
	"AUDITORIUM": {participantsRequired: true},
}

func specFor(roomType string) typeSpec { return typeSpecs[roomType] }

func normalizeDetails(roomType string, raw json.RawMessage) ([]byte, []httpx.ErrorDetail) {
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return []byte("{}"), nil
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(raw, &obj); err != nil {
		return nil, []httpx.ErrorDetail{{Field: "details", Message: "details harus berupa objek JSON."}}
	}
	allowed := specFor(roomType).detailFields
	var unknown []string
	for k := range obj {
		if !slices.Contains(allowed, k) {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) > 0 {
		slices.Sort(unknown)
		return nil, []httpx.ErrorDetail{{Field: "details", Message: fmt.Sprintf("Field %s belum didukung untuk tipe ruang ini.", strings.Join(unknown, ", "))}}
	}
	out, err := json.Marshal(obj)
	if err != nil {
		return nil, []httpx.ErrorDetail{{Field: "details", Message: "details tidak dapat dibaca."}}
	}
	return out, nil
}
