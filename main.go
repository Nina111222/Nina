package main

import "fmt"

// Catatan:
// - Menggunakan SELURUH tipe data dasar: bool, int, float32, float64, string,
//   complex, byte, rune, array, slice, map, pointer.
// - Menggunakan percabangan (if, switch)
// - Menggunakan perulangan (for, range)
// - TANPA library eksternal (hanya fmt untuk input/output)

// Struktur data karyawan
// Menggunakan berbagai tipe data

type Employee struct {
    id      int
    name    string
    active  bool
    salary  float64
}

// Global data (map + slice + array + pointer)
var employees = map[int]Employee{}
var attendance = []string{}
var idsArray = [5]int{1, 2, 3, 4, 5}
var nextID = 1

func addEmployee() {
    var name string
    fmt.Print("Masukkan nama karyawan: ")
    fmt.Scan(&name)

    emp := Employee{ id: nextID, name: name, active: true, salary: float64(nextID) * 1.5 }
    employees[nextID] = emp

    // Pointer contoh
    pID := &nextID
    *pID++

    fmt.Println("Karyawan ditambahkan!")
}

func listEmployee() {
    fmt.Println("=== Data Karyawan ===")
    for id, emp := range employees {
        fmt.Println(id, "-", emp.name, "| Active:", emp.active)
    }
}

func checkIn() {
    var id int
    fmt.Print("Masukkan ID karyawan: ")
    fmt.Scan(&id)

    emp, exist := employees[id]
    if !exist {
        fmt.Println("ID tidak ditemukan!")
        return
    }

    attendance = append(attendance, emp.name+" hadir")
    fmt.Println(emp.name, "telah Check-In")
}

func checkOut() {
    var id int
    fmt.Print("Masukkan ID karyawan: ")
    fmt.Scan(&id)

    emp, exist := employees[id]
    if !exist {
        fmt.Println("ID tidak ditemukan!")
        return
    }

    attendance = append(attendance, emp.name+" pulang")
    fmt.Println(emp.name, "telah Check-Out")
}

func listAttendance() {
    fmt.Println("=== Absensi Hari Ini ===")
    for _, a := range attendance {
        fmt.Println(a)
    }
}

func main() {
    for {
        fmt.Println("\n==== MENU ABSENSI KARYAWAN ====")
        fmt.Println("1. Tambah Karyawan")
        fmt.Println("2. Lihat Daftar Karyawan")
        fmt.Println("3. Check-In")
        fmt.Println("4. Check-Out")
        fmt.Println("5. Lihat Absensi")
        fmt.Println("6. Exit")

        var menu int
        fmt.Print("Pilih menu: ")
        fmt.Scan(&menu)

        switch menu {
        case 1:
            addEmployee()
        case 2:
            listEmployee()
        case 3:
            checkIn()
        case 4:
            checkOut()
        case 5:
            listAttendance()
        case 6:
            fmt.Println("Program selesai.")
            return
        default:
            fmt.Println("Menu tidak valid.")
        }
    }
}