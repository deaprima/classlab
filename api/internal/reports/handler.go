package reports

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"classlab/api/internal/httpx"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
)

const (
	formOverhead = 64 << 10
	formMemory   = 8 << 20
)

type Handler struct {
	svc           *Service
	maxPhotoBytes int64
}

func NewHandler(svc *Service, maxPhotoBytes int64) *Handler {
	return &Handler{svc: svc, maxPhotoBytes: maxPhotoBytes}
}

func (h *Handler) Register(r chi.Router) {
	r.Post("/", h.create)
	r.Get("/", h.list)
	r.Get("/{id}", h.get)
	r.With(httpx.RequireRoles(httpx.RoleTU, httpx.RoleKalab, httpx.RoleAdmin)).Patch("/{id}/status", h.updateStatus)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	actor, _ := httpx.PrincipalFrom(r.Context())

	if mt := r.Header.Get("Content-Type"); !strings.HasPrefix(strings.ToLower(mt), "multipart/form-data") {
		httpx.WriteError(w, r, httpx.NewCustomError(http.StatusBadRequest, "BAD_REQUEST",
			"Permintaan harus berformat multipart/form-data.", nil, httpx.ErrBadRequest))
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, h.maxPhotoBytes+formOverhead)
	if err := r.ParseMultipartForm(formMemory); err != nil {
		var tooBig *http.MaxBytesError
		if errors.As(err, &tooBig) {
			httpx.WriteError(w, r, httpx.ValidationError(httpx.ErrorDetail{Field: "photo", Message: "Ukuran foto terlalu besar."}))
			return
		}
		httpx.WriteError(w, r, httpx.NewCustomError(http.StatusBadRequest, "BAD_REQUEST",
			"Body multipart tidak dapat dibaca.", nil, err))
		return
	}
	defer func() {
		if err := r.MultipartForm.RemoveAll(); err != nil {
			httpx.LogError(r, "removing multipart temp files", err)
		}
	}()

	in := CreateInput{Description: r.FormValue("description")}
	if v := r.FormValue("room_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			httpx.WriteError(w, r, httpx.ValidationError(httpx.ErrorDetail{Field: "room_id", Message: "room_id harus berupa UUID."}))
			return
		}
		in.RoomID = id
	}

	photo, err := h.readPhoto(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	in.Photo = photo

	created, err := h.svc.Create(r.Context(), actor, in)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusCreated, created)
}

func (h *Handler) readPhoto(r *http.Request) ([]byte, error) {
	file, header, err := r.FormFile("photo")
	if errors.Is(err, http.ErrMissingFile) {
		return nil, nil
	}
	if err != nil {
		return nil, httpx.NewCustomError(http.StatusBadRequest, "BAD_REQUEST", "Berkas foto tidak dapat dibaca.", nil, err)
	}
	defer func() {
		if err := file.Close(); err != nil {
			httpx.LogError(r, "closing uploaded photo", err)
		}
	}()

	if header.Filename == "" && header.Size == 0 {
		return nil, nil
	}
	data, err := io.ReadAll(io.LimitReader(file, h.maxPhotoBytes+1))
	if err != nil {
		return nil, httpx.NewCustomError(http.StatusBadRequest, "BAD_REQUEST", "Berkas foto tidak dapat dibaca.", nil, err)
	}
	if data == nil {
		data = []byte{} // a named but empty file is a photo (and an invalid one), not "no photo"
	}
	return data, nil
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	actor, _ := httpx.PrincipalFrom(r.Context())

	page, perPage, err := httpx.ParsePage(r)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	f := ListFilter{Page: page, PerPage: perPage}

	q := r.URL.Query()
	if v := q.Get("status"); v != "" {
		if _, ok := parseStatus(v); !ok {
			httpx.WriteError(w, r, httpx.ValidationError(httpx.ErrorDetail{Field: "status", Message: "status harus BARU, DITERIMA, DIPROSES, atau SELESAI."}))
			return
		}
		f.Status = &v
	}
	if v := q.Get("room_id"); v != "" {
		id, err := uuid.Parse(v)
		if err != nil {
			httpx.WriteError(w, r, httpx.ValidationError(httpx.ErrorDetail{Field: "room_id", Message: "room_id harus berupa UUID."}))
			return
		}
		f.RoomID = &id
	}

	items, total, err := h.svc.List(r.Context(), actor, f)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, httpx.ListResponse[Report]{
		Data: items, Meta: httpx.Meta{Page: page, PerPage: perPage, Total: total},
	})
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	actor, _ := httpx.PrincipalFrom(r.Context())
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	d, err := h.svc.Get(r.Context(), actor, id)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, d)
}

type statusRequest struct {
	Status string `json:"status"`
	Note   string `json:"note"`
}

func (h *Handler) updateStatus(w http.ResponseWriter, r *http.Request) {
	actor, _ := httpx.PrincipalFrom(r.Context())
	id, ok := parseID(w, r)
	if !ok {
		return
	}
	var req statusRequest
	if err := httpx.DecodeJSON(w, r, &req); err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	updated, err := h.svc.UpdateStatus(r.Context(), actor, id, req.Status, req.Note)
	if err != nil {
		httpx.WriteError(w, r, err)
		return
	}
	httpx.JSON(w, http.StatusOK, updated)
}

func parseID(w http.ResponseWriter, r *http.Request) (uuid.UUID, bool) {
	id, err := uuid.Parse(chi.URLParam(r, "id"))
	if err != nil {
		httpx.WriteError(w, r, httpx.ErrNotFound)
		return uuid.Nil, false
	}
	return id, true
}
