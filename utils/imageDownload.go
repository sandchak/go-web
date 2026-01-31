package utils

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
)

func DownloadImageAutoName(url string) (string, error) {
	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", errors.New("download failed")
	}

	filename := filepath.Base(resp.Request.URL.Path)
	if filename == "" {
		return "", errors.New("cannot detect filename")
	}

	path := filepath.Join("static/images", filename)
	out, err := os.Create(path)
	if err != nil {
		return "", err
	}
	defer out.Close()

	_, err = io.Copy(out, resp.Body)
	return path, err
}
