package server

import (
	"fmt"
	"net/http"

	"github.com/efarrer/adhoccasts/filesystem"
	"github.com/efarrer/adhoccasts/handler"
)

type Filesystemer interface {
	ValidateDir(dir string) (string, error)
	DirectoryNames(dir string) ([]string, error)
	ListFiles(string) ([]filesystem.File, error)
	IsDirectory(string) (bool, error)
}

type ServeMux struct {
	rootUrl string
	rootDir string
	fs      Filesystemer

	HttpServeMux *http.ServeMux
}

func NewServeMux(rootUrl, rootDir string, fs Filesystemer) (*ServeMux, error) {
	cleanDir, err := fs.ValidateDir(rootDir)
	if err != nil {
		return nil, fmt.Errorf("create ServeMux for %s, %w", rootDir, err)
	}
	return &ServeMux{
		rootUrl:      rootUrl,
		rootDir:      cleanDir,
		fs:           fs,
		HttpServeMux: http.NewServeMux(),
	}, nil
}

// Handler returns the http.Handler that serves the podcasts. It must only be
// called once per ServeMux.
func (mux *ServeMux) Handler() http.Handler {
	indexer := handler.NewIndexer(mux.rootUrl, mux.rootDir, mux.fs)
	rsser := handler.NewRsser(mux.rootUrl, mux.rootDir, mux.fs)
	logger := handler.NewLogger()

	h := http.FileServer(http.Dir(mux.rootDir))
	h = indexer.Wrap("/", h)
	h = rsser.Wrap(h)
	h = logger.Wrap(h)
	mux.HttpServeMux.Handle("/", h)

	return mux.HttpServeMux
}
