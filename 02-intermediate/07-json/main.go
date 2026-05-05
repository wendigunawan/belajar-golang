// JSON di Go: encoding (marshal) dan decoding (unmarshal)
package main

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

// ---- STRUCT TAGS ----

type Pengguna struct {
	ID       int       `json:"id"`
	Nama     string    `json:"nama"`
	Email    string    `json:"email"`
	Password string    `json:"-"`           // selalu diabaikan saat marshal
	Umur     int       `json:"umur,omitempty"` // diabaikan jika zero value
	DaftarPada time.Time `json:"daftar_pada"`
}

// ---- CUSTOM MARSHAL ----

type Koordinat struct {
	Lintang  float64
	Bujur    float64
}

func (k Koordinat) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf(`{"lat":%.6f,"lng":%.6f}`, k.Lintang, k.Bujur)), nil
}

func (k *Koordinat) UnmarshalJSON(data []byte) error {
	var temp struct {
		Lat float64 `json:"lat"`
		Lng float64 `json:"lng"`
	}
	if err := json.Unmarshal(data, &temp); err != nil {
		return err
	}
	k.Lintang = temp.Lat
	k.Bujur = temp.Lng
	return nil
}

func demoMarshal() {
	fmt.Println("=== Marshal (Go → JSON) ===")

	user := Pengguna{
		ID:       1,
		Nama:     "Alice",
		Email:    "alice@example.com",
		Password: "rahasia123", // tidak akan muncul di JSON
		DaftarPada: time.Date(2024, 1, 15, 10, 0, 0, 0, time.UTC),
	}

	// Marshal compact
	data, err := json.Marshal(user)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("  Compact:", string(data))

	// Marshal indent — lebih mudah dibaca
	pretty, _ := json.MarshalIndent(user, "  ", "  ")
	fmt.Println("  Pretty:\n  " + string(pretty))

	// Umur = 0 (zero value) → omitempty → tidak muncul di JSON
	user2 := Pengguna{ID: 2, Nama: "Bob", Email: "bob@example.com"}
	data2, _ := json.Marshal(user2)
	fmt.Println("\n  Bob (umur omitempty):", string(data2))
}

func demoUnmarshal() {
	fmt.Println("\n=== Unmarshal (JSON → Go) ===")

	jsonStr := `{
		"id": 42,
		"nama": "Charlie",
		"email": "charlie@example.com",
		"umur": 30,
		"daftar_pada": "2024-06-01T00:00:00Z"
	}`

	var user Pengguna
	if err := json.Unmarshal([]byte(jsonStr), &user); err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Printf("  ID: %d, Nama: %s, Umur: %d\n", user.ID, user.Nama, user.Umur)
	fmt.Printf("  Daftar: %s\n", user.DaftarPada.Format("2006-01-02"))

	// Unmarshal ke map — untuk JSON dengan struktur tidak diketahui
	var data map[string]interface{}
	json.Unmarshal([]byte(jsonStr), &data)
	fmt.Printf("  Sebagai map: nama=%v\n", data["nama"])
}

func demoStreaming() {
	fmt.Println("\n=== JSON Streaming (Encoder/Decoder) ===")

	// JSON stream — banyak objek sekaligus
	stream := `{"id":1,"nama":"Alice"}
{"id":2,"nama":"Bob"}
{"id":3,"nama":"Charlie"}`

	decoder := json.NewDecoder(strings.NewReader(stream))
	fmt.Println("  Decode stream:")
	for decoder.More() {
		var u Pengguna
		if err := decoder.Decode(&u); err != nil {
			fmt.Println("  Error:", err)
			break
		}
		fmt.Printf("    ID=%d, Nama=%s\n", u.ID, u.Nama)
	}
}

func demoCustom() {
	fmt.Println("\n=== Custom Marshal/Unmarshal ===")

	jakarta := Koordinat{Lintang: -6.2088, Bujur: 106.8456}
	data, _ := json.Marshal(jakarta)
	fmt.Println("  Marshal:", string(data))

	var k2 Koordinat
	json.Unmarshal(data, &k2)
	fmt.Printf("  Unmarshal: Lintang=%.4f, Bujur=%.4f\n", k2.Lintang, k2.Bujur)
}

func main() {
	demoMarshal()
	demoUnmarshal()
	demoStreaming()
	demoCustom()
}
