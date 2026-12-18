# Lab Armada

Repositori latihan hands-on untuk fondasi Go sebelum membangun backend **Dashboard Armada Bus**.

## Struktur

- `go-basics/` — Latihan Minggu 1 & pemanasan Minggu 2 (struct, JSON unmarshal, validasi domain, slice/map/sort, dan table-driven unit tests).

## Menjalankan `go-basics`

Prasyarat: Go 1.26+

```sh
cd go-basics
go run .
```

## Verifikasi & Pengujian

```sh
cd go-basics
gofmt -l .
go vet ./...
go test -v ./...
```

## Ringkasan Materi yang Dipraktikkan

1. **Decode & Validasi Lokasi (`main.go`, `main_test.go`):**
   - Pemetaan JSON ke struct `Location` melalui struct tag (`json:"vehicle_id"`, dll.) dan pointer `&location`.
   - Memisahkan error sintaks JSON (`json.Unmarshal`) dengan aturan domain (`ValidateLocation`: `vehicle_id` wajib diisi, `latitude` `[-90, 90]`, `longitude` `[-180, 180]`, `timestamp > 0`).
2. **Operasi Slice & Pengurutan (`locations.go`, `locations_test.go`):**
   - `Latest(locations)`: mencari lokasi dengan timestamp terbesar menggunakan pola `(Location, bool)`.
   - `InRange(locations, start, end)`: menyaring rentang inklusif (`start <= timestamp <= end`), mengembalikan empty non-nil slice `[]Location{}` (agar di-encode sebagai `[]`, bukan `null`), dan mengurutkan hasil dari lama ke baru dengan `sort.Slice`.
   - Table-driven unit tests (`testing.T` + `t.Run`).
