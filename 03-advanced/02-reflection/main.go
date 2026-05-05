// Reflection: inspeksi tipe dan nilai saat runtime
package main

import (
	"fmt"
	"reflect"
	"strings"
)

// ---- REFLECT BASICS ----

func inspeksiNilai(i interface{}) {
	t := reflect.TypeOf(i)
	v := reflect.ValueOf(i)

	fmt.Printf("  Tipe: %v, Kind: %v\n", t, t.Kind())
	fmt.Printf("  Nilai: %v\n", v)

	// Kind membedakan kategori tipe (int, struct, slice, dll)
	switch t.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		fmt.Printf("  Int64 value: %d\n", v.Int())
	case reflect.Float32, reflect.Float64:
		fmt.Printf("  Float64 value: %f\n", v.Float())
	case reflect.String:
		fmt.Printf("  String value: %q, len=%d\n", v.String(), v.Len())
	case reflect.Slice:
		fmt.Printf("  Slice len=%d, cap=%d\n", v.Len(), v.Cap())
	}
}

func demoReflectDasar() {
	fmt.Println("=== Reflect Basics ===")

	nilai := []interface{}{42, 3.14, "halo", []int{1, 2, 3}}
	for _, v := range nilai {
		inspeksiNilai(v)
		fmt.Println()
	}
}

// ---- STRUCT INSPECTOR ----

type Produk struct {
	ID       int     `json:"id" validate:"required"`
	Nama     string  `json:"nama" validate:"required,min=3"`
	Harga    float64 `json:"harga" validate:"min=0"`
	Stok     int     `json:"stok,omitempty"`
	Internal string  `json:"-"`
}

func inspeksiStruct(s interface{}) {
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	// Dereference pointer jika perlu
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
		v = v.Elem()
	}

	if t.Kind() != reflect.Struct {
		fmt.Println("  Bukan struct!")
		return
	}

	fmt.Printf("  Struct: %s (%d field)\n", t.Name(), t.NumField())
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		nilai := v.Field(i)

		jsonTag := field.Tag.Get("json")
		validateTag := field.Tag.Get("validate")

		fmt.Printf("  %-10s %-10v json:%-20q validate:%q\n",
			field.Name, nilai, jsonTag, validateTag)
	}
}

// ---- SIMPLE VALIDATOR ----

func validate(s interface{}) []string {
	var kesalahan []string
	t := reflect.TypeOf(s)
	v := reflect.ValueOf(s)

	if t.Kind() == reflect.Ptr {
		t, v = t.Elem(), v.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		nilai := v.Field(i)
		tag := field.Tag.Get("validate")

		if tag == "" {
			continue
		}

		rules := strings.Split(tag, ",")
		for _, rule := range rules {
			if rule == "required" {
				if nilai.IsZero() {
					kesalahan = append(kesalahan, fmt.Sprintf("%s: wajib diisi", field.Name))
				}
			}
		}
	}
	return kesalahan
}

func demoStructInspector() {
	fmt.Println("=== Struct Inspector ===")

	p := Produk{
		ID:    1,
		Nama:  "Laptop",
		Harga: 15000000,
		Stok:  10,
	}
	inspeksiStruct(p)

	fmt.Println("\n=== Simple Validator ===")
	invalid := Produk{Harga: 100} // ID dan Nama kosong
	if errs := validate(invalid); len(errs) > 0 {
		for _, e := range errs {
			fmt.Println(" ", e)
		}
	}

	valid := Produk{ID: 1, Nama: "Mouse", Harga: 150000}
	if errs := validate(valid); len(errs) == 0 {
		fmt.Println("  Produk valid!")
	}
}

// ---- MODIFIKASI NILAI ----

func setField(s interface{}, fieldName string, value interface{}) error {
	v := reflect.ValueOf(s)
	if v.Kind() != reflect.Ptr || v.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("butuh pointer ke struct")
	}

	field := v.Elem().FieldByName(fieldName)
	if !field.IsValid() {
		return fmt.Errorf("field %q tidak ditemukan", fieldName)
	}
	if !field.CanSet() {
		return fmt.Errorf("field %q tidak bisa diset", fieldName)
	}

	field.Set(reflect.ValueOf(value))
	return nil
}

func demoModifikasi() {
	fmt.Println("\n=== Modifikasi Nilai via Reflect ===")

	p := &Produk{ID: 1, Nama: "Tablet", Harga: 5000000}
	fmt.Printf("  Sebelum: %+v\n", *p)

	setField(p, "Nama", "Tablet Pro")
	setField(p, "Harga", float64(7500000))
	fmt.Printf("  Sesudah: %+v\n", *p)
}

func main() {
	demoReflectDasar()
	demoStructInspector()
	demoModifikasi()
}
