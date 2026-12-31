// Package localfiles stands in for Google Drive in development and tests.
package localfiles

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
)

type Directory struct{ path string }

func NewDirectory(path string) *Directory { return &Directory{path: path} }

func (d *Directory) CreateFolder(_ context.Context, _ string) (folderID string, err error) {
	folderID = rand.Text()
	return folderID, os.MkdirAll(filepath.Join(d.path, folderID), 0o700)
}

func (d *Directory) UploadFile(_ context.Context, folderID, _, _ string, content []byte) (fileID string, err error) {
	fileID = folderID + "/" + rand.Text()
	return fileID, os.WriteFile(filepath.Join(d.path, fileID), content, 0o600)
}

func (d *Directory) DownloadFile(_ context.Context, fileID string) ([]byte, error) {
	return os.ReadFile(filepath.Join(d.path, fileID))
}

func (d *Directory) Trash(_ context.Context, fileOrFolderID string) error {
	return os.RemoveAll(filepath.Join(d.path, fileOrFolderID))
}

func (d *Directory) FolderURL(string) string { return "" }

func (d *Directory) PreviewURL(string) string { return "" }
