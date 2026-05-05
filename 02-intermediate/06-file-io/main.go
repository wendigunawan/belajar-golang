// File I/O di Go: membaca dan menulis file
package main

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func demoReadWrite() {
	fmt.Println("=== Baca/Tulis File Sederhana ===")

	tmpDir, _ := os.MkdirTemp("", "belajar-go-*")
	defer os.RemoveAll(tmpDir)

	filePath := filepath.Join(tmpDir, "catatan.txt")

	// Tulis file sekaligus
	konten := "Baris pertama\nBaris kedua\nBaris ketiga\n"
	if err := os.WriteFile(filePath, []byte(konten), 0644); err != nil {
		fmt.Println("Error tulis:", err)
		return
	}
	fmt.Printf("  File ditulis ke: %s\n", filePath)

	// Baca file sekaligus (cocok untuk file kecil)
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Println("Error baca:", err)
		return
	}
	fmt.Printf("  Isi file (%d byte):\n", len(data))
	fmt.Println("  " + strings.ReplaceAll(string(data), "\n", "\n  "))
}

func demoAppend() {
	fmt.Println("=== Append ke File ===")

	tmpDir, _ := os.MkdirTemp("", "belajar-go-*")
	defer os.RemoveAll(tmpDir)

	filePath := filepath.Join(tmpDir, "log.txt")

	// os.OpenFile memberi kontrol lebih: O_APPEND, O_CREATE, O_RDWR, dll
	f, err := os.OpenFile(filePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		fmt.Println("Error buka:", err)
		return
	}
	defer f.Close() // defer memastikan file selalu ditutup

	for i := 1; i <= 3; i++ {
		fmt.Fprintf(f, "Log baris %d\n", i)
	}

	data, _ := os.ReadFile(filePath)
	fmt.Printf("  Isi log:\n  %s", string(data))
}

func demoBufio() {
	fmt.Println("=== Baca Line per Line dengan bufio ===")

	// Buat file dengan beberapa baris
	konten := "apel\njeruk\nmangga\npepaya\ndurian\n"
	tmpFile, _ := os.CreateTemp("", "buah-*.txt")
	defer os.Remove(tmpFile.Name())
	tmpFile.WriteString(konten)
	tmpFile.Close()

	f, err := os.Open(tmpFile.Name())
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	nomor := 1
	for scanner.Scan() {
		fmt.Printf("  Baris %d: %s\n", nomor, scanner.Text())
		nomor++
	}

	if err := scanner.Err(); err != nil {
		fmt.Println("Error scanner:", err)
	}
}

func demoBufWriter() {
	fmt.Println("\n=== Tulis Efisien dengan bufio.Writer ===")

	tmpFile, _ := os.CreateTemp("", "output-*.txt")
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	// bufio.Writer mengurangi syscall dengan buffering
	w := bufio.NewWriter(tmpFile)
	for i := 1; i <= 5; i++ {
		fmt.Fprintf(w, "Item %d: data contoh\n", i)
	}
	// WAJIB Flush — isi buffer belum tentu ditulis ke disk tanpa ini
	if err := w.Flush(); err != nil {
		fmt.Println("Error flush:", err)
		return
	}

	data, _ := os.ReadFile(tmpFile.Name())
	fmt.Printf("  Ditulis %d byte ke %s\n", len(data), tmpFile.Name())
}

func main() {
	demoReadWrite()
	fmt.Println()
	demoAppend()
	fmt.Println()
	demoBufio()
	demoBufWriter()
}
