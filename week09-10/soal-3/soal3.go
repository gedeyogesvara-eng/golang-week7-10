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

func gabungan(A, B [100]int, nA, nB int, C *[100]int, nC *int) {
	*nC = 0
	for i := 0; i < nA; i++ {
		(*C)[*nC] = A[i]
		*nC++
	}
	i := 0
	for i < nB {
		if cari(*C, *nC, B[i]) == -1 { 
			C[*nC] = B[i]
			*nC++
		}
		i++
	}
}

func main() {
	var A [100]int
	var B [100]int
	var C [100]int
	var nA, nB, nC int

	fmt.Scan(&nA)
	for i := 0; i < nA; i++ {
		fmt.Scan(&A[i])
	}
	fmt.Scan(&nB)
	for i := 0; i < nB; i++ {
		fmt.Scan(&B[i])
	}
	gabungan(A, B, nA, nB, &C, &nC)
	for i := 0; i < nC; i++ {
		fmt.Printf("%d ", C[i])
	}
	fmt.Println()
}
