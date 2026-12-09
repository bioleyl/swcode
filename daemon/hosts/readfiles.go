package hosts

import (
	"archive/tar"
	"bytes"
	"context"
	"encoding/base64"
	"fmt"
	"io"
	"strings"
)

// filesPerRead is how many files one shell script sends back at once: enough that a project of thousands of files
// takes a few round trips, few enough that one answer stays a few megabytes.
const filesPerRead = 300

// FilesReader is a host that reads many files in one go: a shell host, where every read is a round trip to WSL or
// over SSH, and reading 2,300 files one by one took a scan from 3 s to 21 s.
type FilesReader interface {
	ReadFiles(ctx context.Context, paths []string, maxBytes int64) (map[string][]byte, error)
}

// ReadFiles reads many files, each up to maxBytes: in one go where the host can, else one after the other. A file that
// could not be read, or is bigger, is missing from the answer.
func ReadFiles(ctx context.Context, host Host, paths []string, maxBytes int64) map[string][]byte {
	if reader, bulk := host.(FilesReader); bulk {
		if read, err := reader.ReadFiles(ctx, paths, maxBytes); err == nil {
			return read
		}
	}
	read := map[string][]byte{}
	for _, file := range paths {
		if ctx.Err() != nil {
			break
		}
		if data, err := host.ReadFile(ctx, file); err == nil && int64(len(data)) <= maxBytes {
			read[file] = data
		}
	}
	return read
}

// ReadFiles sends the files back as a tar archive in base64, so a script reads hundreds of them: find keeps the
// regular files no bigger than maxBytes, tar packs them whole.
func (h *ShellHost) ReadFiles(ctx context.Context, paths []string, maxBytes int64) (map[string][]byte, error) {
	read := map[string][]byte{}
	for start := 0; start < len(paths); start += filesPerRead {
		batch := paths[start:min(start+filesPerRead, len(paths))]
		words := make([]string, len(batch))
		for index, file := range batch {
			words[index] = ShellWord(file)
		}
		// find names each file as given; tar strips the leading slash, which the answer puts back.
		answer, err := h.session.Run(ctx, fmt.Sprintf(
			"find %s -maxdepth 0 -type f -size -%dc -print0 2>/dev/null | tar --null -T - -cf - 2>/dev/null | base64 -w0",
			strings.Join(words, " "), maxBytes+1))
		if err != nil {
			return nil, err
		}
		if err := untar(strings.TrimSpace(answer), read); err != nil {
			return nil, err
		}
	}
	return read, nil
}

// untar adds the files of a tar archive in base64 to what was read, each by its path with the leading slash.
func untar(encoded string, read map[string][]byte) error {
	if encoded == "" {
		return nil
	}
	archive, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return err
	}
	files := tar.NewReader(bytes.NewReader(archive))
	for {
		header, err := files.Next()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if header.Typeflag != tar.TypeReg {
			continue
		}
		data, err := io.ReadAll(files)
		if err != nil {
			return err
		}
		name := header.Name
		if !strings.HasPrefix(name, "/") {
			name = "/" + name
		}
		read[name] = data
	}
}
