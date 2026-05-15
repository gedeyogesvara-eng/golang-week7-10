package main

import "fmt"

func cari(h []int, n int, start int, x int) int {
	for i := start; i < n; i++ {
        if h[i] == x {
            return i
		}
	}
	return -1
}

func cek(h []int, n int) bool {
	for i := 0; i < n-1; i++ {
		if cari(h, n, i+1, h[i]) != -1 {
            return false
		}
	}
	return true
}

func main() {
	var H [100]int
	var N int

	fmt.Scan(&N)
	if N > 100 {
        N = 100
    }

    for i := 0; i < N; i++ {
        fmt.Scan(&H[i])
    }

    if cek(H[:N], N) {
        fmt.Println("valid")
    } else {
        fmt.Println("tidak valid")
    }
}