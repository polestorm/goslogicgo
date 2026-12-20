package main

import (
	"bytes"
	"io/fs"
	"time"
)

// overlay to katalog programu z nałożonymi tekstami, których autor jeszcze nie zapisał: sprawdzanie i podgląd
// widzą to, co jest w edytorze, a dysk zmienia dopiero zapis.
type overlay struct {
	base   fs.FS
	drafts map[string]string
}

func (o overlay) Open(name string) (fs.File, error) {
	if text, ok := o.drafts[name]; ok {
		return &draftFile{Reader: bytes.NewReader([]byte(text)), name: name, size: int64(len(text))}, nil
	}
	return o.base.Open(name)
}

func (o overlay) ReadFile(name string) ([]byte, error) {
	if text, ok := o.drafts[name]; ok {
		return []byte(text), nil
	}
	return fs.ReadFile(o.base, name)
}

// ReadDir: szkic istnieje tylko dla pliku, który już jest na dysku, więc lista plików to lista z dysku.
func (o overlay) ReadDir(name string) ([]fs.DirEntry, error) { return fs.ReadDir(o.base, name) }

type draftFile struct {
	*bytes.Reader
	name string
	size int64
}

func (f *draftFile) Stat() (fs.FileInfo, error) { return draftInfo{f.name, f.size}, nil }
func (f *draftFile) Close() error               { return nil }

type draftInfo struct {
	name string
	size int64
}

func (i draftInfo) Name() string       { return i.name }
func (i draftInfo) Size() int64        { return i.size }
func (i draftInfo) Mode() fs.FileMode  { return 0o644 }
func (i draftInfo) ModTime() time.Time { return time.Time{} }
func (i draftInfo) IsDir() bool        { return false }
func (i draftInfo) Sys() any           { return nil }
