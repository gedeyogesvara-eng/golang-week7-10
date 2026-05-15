package main

import "fmt"

func cari(h [100]int, n int, x int) int {
	for i := 0; i < n; i++ {
		if h[i] == x {
			return i
		}
	}
	return -1
}

func irisan(A [100]int, nA int, B [100]int, nB int) {
	var C [100]int
	var nC int = 0

	for i := 0; i < nA; i++ {
		if cari(B, nB, A[i]) != -1 {
			C[nC] = A[i]
			nC++
		}
	}

	fmt.Print("Irisan: ")
	for i := 0; i < nC; i++ {
		fmt.Printf("%d ", C[i])
	}
	fmt.Println()
}

func main() {
	var A [100]int
	var B [100]int
	var nA, nB int
	fmt.Scan(&nA)
	for i := 0; i < nA; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&nB)
	for i := 0; i < nB; i++ {
		fmt.Scan(&B[i])
	}
	irisan(A, nA, B, nB)
}
