package fs

import (
	"os"
	"path/filepath"
	"time"
)

type FileTree struct {
	f       *os.File
	Name    string
	IsDir   bool
	Size    int64
	ModTime time.Time
	Subs    []*FileTree
}

func (f *FileTree) Reference() *os.File {
	return f.f
}

func (f *FileTree) Close() error {
	if f.IsDir && len(f.Subs) > 0 {
		for _, sub := range f.Subs {
			sub.Close()
		}
	}
	return f.f.Close()
}

func Tree(path string) (*FileTree, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}

	subs := []*FileTree{}
	if info.IsDir() {
		dirEntries, err := os.ReadDir(path)
		if err != nil {
			f.Close()
			return nil, err
		}

		for _, entry := range dirEntries {
			sub, err := Tree(filepath.Join(f.Name(), entry.Name()))
			if err != nil {
				f.Close()
				return nil, err
			}

			subs = append(subs, sub)
		}
	}

	return &FileTree{
		f:       f,
		Name:    f.Name(),
		IsDir:   info.IsDir(),
		Size:    info.Size(),
		ModTime: info.ModTime(),
		Subs:    subs,
	}, nil
}
