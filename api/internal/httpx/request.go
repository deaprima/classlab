package httpx

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const maxJSONBodyBytes = 1 << 20

func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any) error {
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxJSONBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return NewCustomError(http.StatusBadRequest, "BAD_REQUEST", "Body permintaan bukan JSON yang valid.", nil, err)
	}
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return NewCustomError(http.StatusBadRequest, "BAD_REQUEST", "Body permintaan harus berisi satu objek JSON.", nil, ErrBadRequest)
	}
	return nil
}

const (
	defaultPerPage = 20
	maxPerPage     = 100
	maxPage        = 10000
)

func ParsePage(r *http.Request) (page, perPage int, err error) {
	page, perPage = 1, defaultPerPage
	q := r.URL.Query()

	if v := q.Get("page"); v != "" {
		page, err = strconv.Atoi(v)
		if err != nil || page < 1 || page > maxPage {
			return 0, 0, ValidationError(ErrorDetail{Field: "page", Message: fmt.Sprintf("page harus bilangan bulat antara 1 dan %d.", maxPage)})
		}
	}
	if v := q.Get("per_page"); v != "" {
		perPage, err = strconv.Atoi(v)
		if err != nil || perPage < 1 || perPage > maxPerPage {
			return 0, 0, ValidationError(ErrorDetail{Field: "per_page", Message: "per_page harus antara 1 dan 100."})
		}
	}
	return page, perPage, nil
}

// An unescaped "+" in a URL decodes to a space, so it is restored.
func ParseTimeParam(r *http.Request, name string) (time.Time, error) {
	raw := r.URL.Query().Get(name)
	if raw == "" {
		return time.Time{}, ValidationError(ErrorDetail{Field: name, Message: name + " wajib diisi."})
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		t, err = time.Parse(time.RFC3339, strings.Replace(raw, " ", "+", 1))
	}
	if err != nil {
		return time.Time{}, ValidationError(ErrorDetail{Field: name, Message: name + " harus berformat ISO 8601 dengan offset, mis. 2026-10-20T08:00:00+07:00."})
	}
	return t.UTC(), nil
}
