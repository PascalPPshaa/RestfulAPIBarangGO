package services

import (
	"mime/multipart"
)

type UploadService interface {
	SaveFile(file *multipart.FileHeader) ([]byte, string, error)
}

type uploadService struct{}

func NewUploadService() UploadService {
	return &uploadService{}
}

func (s *uploadService) SaveFile(file *multipart.FileHeader) ([]byte, string, error) {
	ext := file.Header.Get("Content-Type")
	allowedTypes := map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/gif":  true,
		"image/webp": true,
	}
	if !allowedTypes[ext] {
		return nil, "", ErrInvalidFileType
	}

	// Validate file size (max 5MB)
	if file.Size > 5*1024*1024 {
		return nil, "", ErrFileTooLarge
	}

	src, err := file.Open()
	if err != nil {
		return nil, "", err
	}
	defer src.Close()

	// Read all bytes
	data := make([]byte, file.Size)
	_, err = src.Read(data)
	if err != nil {
		return nil, "", err
	}

	return data, ext, nil
}

var (
	ErrInvalidFileType = &uploadError{"Format file tidak didukung. Gunakan: jpg, jpeg, png, gif, webp"}
	ErrFileTooLarge    = &uploadError{"Ukuran file maksimal 5MB"}
)

type uploadError struct {
	msg string
}

func (e *uploadError) Error() string {
	return e.msg
}
