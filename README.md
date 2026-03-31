# golang-simple-uploader

Proyek ini adalah tugas REST API Golang untuk fitur upload file.

## Cara Menjalankan

1. Pastikan file `.env` ada dan berisi:

```env
PORT=8080
```

2. Jalankan aplikasi:

```bash
go run main.go
```

## Cara Mengetes

Gunakan perintah berikut untuk mengetes endpoint upload:

```bash
curl -s -X POST http://localhost:8080/upload -F "file=@test-upload.jpg"
```
