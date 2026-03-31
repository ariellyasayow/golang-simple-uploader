package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const maxUploadSize = 10 << 20 // 10MB

type uploadResponse struct {
	Status  string `json:"status"`
	Message string `json:"message"`
	File    string `json:"file,omitempty"`
}

func writeJSON(w http.ResponseWriter, statusCode int, payload uploadResponse) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}

func UploadFile(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeJSON(w, http.StatusMethodNotAllowed, uploadResponse{
			Status:  "failed",
			Message: "method not allowed",
		})
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, maxUploadSize)
	if err := r.ParseMultipartForm(maxUploadSize); err != nil {
		writeJSON(w, http.StatusBadRequest, uploadResponse{
			Status:  "failed",
			Message: "failed to parse multipart form or file exceeds 10MB",
		})
		return
	}

	file, fileHeader, err := r.FormFile("file")
	if err != nil {
		writeJSON(w, http.StatusBadRequest, uploadResponse{
			Status:  "failed",
			Message: "file is required with key 'file'",
		})
		return
	}
	defer file.Close()

	if err := os.MkdirAll("uploads", 0o755); err != nil {
		writeJSON(w, http.StatusInternalServerError, uploadResponse{
			Status:  "failed",
			Message: "failed to create uploads directory",
		})
		return
	}

	originalName := filepath.Base(fileHeader.Filename)
	ext := filepath.Ext(originalName)
	baseName := strings.TrimSuffix(originalName, ext)
	uniqueName := fmt.Sprintf("%s_%d%s", baseName, time.Now().UnixNano(), ext)
	dstPath := filepath.Join("uploads", uniqueName)

	dst, err := os.Create(dstPath)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, uploadResponse{
			Status:  "failed",
			Message: "failed to save uploaded file",
		})
		return
	}
	defer dst.Close()

	if _, err := io.Copy(dst, file); err != nil {
		writeJSON(w, http.StatusInternalServerError, uploadResponse{
			Status:  "failed",
			Message: "failed to write uploaded file",
		})
		return
	}

	writeJSON(w, http.StatusOK, uploadResponse{
		Status:  "success",
		Message: "file uploaded successfully",
		File:    uniqueName,
	})
}
