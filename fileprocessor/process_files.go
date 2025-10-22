package fileprocessor

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
)

// ========================================================
// Код ниже не менять!
// ========================================================

// File - интерфейс файла
type File interface {
	io.Reader
	io.Closer
}

// FileOpener - интерфейс провайдера файла
type FileOpener interface {
	Open(name string) (File, error)
}

var _ FileOpener = (*FileSystem)(nil)

// FileSystem - реализация FileOpener
type FileSystem struct{}

// Open - открывает и возращает файл
func (fs FileSystem) Open(name string) (File, error) {
	return os.Open(name)
}

var FS = FileSystem{}

type FileError struct {
	Path string
	Err  error
}

// ========================================================
// Ваша реализация ниже
// ========================================================

func (fe *FileError) Error() string {
	// TODO: ваш код
	return fmt.Sprintf("ошибка с файлом %s: %v", fe.Path, fe.Err)
}

func (fe *FileError) Unwrap() error {
	return fe.Err
}

// ProcessFiles - принимает FileOpener и пути до файлов
func ProcessFiles(fs FileOpener, paths ...string) (int, error) {
	// TODO: ваша реализация
	var allFe []error
	count := 0
	for _, path := range paths {
		file, err := fs.Open(path)
		if err != nil {
			allFe = append(allFe, &FileError{path, err})
		} else {
			data := make([]byte, 100)

			_, err = file.Read(data)
			if err != nil {
				if err != io.EOF {
					allFe = append(allFe, &FileError{path, err})
				}

			}
			count += strings.Count(string(data), "\n")

			err := file.Close()
			if err != nil {
				allFe = append(allFe, &FileError{path, err})
			}

		}
	}

	return count, errors.Join(allFe...)
}

// ========================================================
