package attachments

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
)

// storedPath is the only path shape the store accepts, so a tampered row cannot escape the upload
// directory.
var storedPath = regexp.MustCompile(`^(attachments|reports)/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}\.(jpg|png|webp|pdf)$`)

var errBadPath = errors.New("stored attachment path has an unexpected shape")

type Storage struct {
	dir string
}

func NewStorage(uploadDir string) *Storage { return &Storage{dir: uploadDir} }

func (s *Storage) Save(rel string, data []byte) error {
	if !storedPath.MatchString(rel) {
		return errBadPath
	}
	full := filepath.Join(s.dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o750); err != nil {
		return fmt.Errorf("creating upload directory: %w", err)
	}
	f, err := os.OpenFile(full, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o640)
	if err != nil {
		return fmt.Errorf("creating attachment file: %w", err)
	}
	if _, err := f.Write(data); err != nil {
		closeErr := f.Close()
		return errors.Join(fmt.Errorf("writing attachment file: %w", err), closeErr, os.Remove(full))
	}
	if err := f.Close(); err != nil {
		return errors.Join(fmt.Errorf("closing attachment file: %w", err), os.Remove(full))
	}
	return nil
}

func (s *Storage) Open(rel string) (*os.File, error) {
	if !storedPath.MatchString(rel) {
		return nil, errBadPath
	}
	return os.Open(filepath.Join(s.dir, filepath.FromSlash(rel)))
}

func (s *Storage) Remove(rel string) error {
	if !storedPath.MatchString(rel) {
		return errBadPath
	}
	if err := os.Remove(filepath.Join(s.dir, filepath.FromSlash(rel))); err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("removing attachment file: %w", err)
	}
	return nil
}
