package main

import "fmt"

const nMAX int = 1000

type lulusan struct {
	nama, nim string
	semester  int
	eprt, ipk float64
}

type tabLulusan [nMAX]lulusan

func isiData(t *tabLulusan, n *int) {
	var nim string
	*n = 0
	fmt.Scan(&nim)
	for nim != "none" && *n < nMAX {
		t[*n].nim = nim
		fmt.Scan(&t[*n].nama, &t[*n].eprt, &t[*n].semester, &t[*n].ipk)
		*n++
		fmt.Scan(&nim)
	}
}

func maxeprt(t *tabLulusan, n int) float64 {
	var max float64
	var i int

	max = t[0].eprt
	i = 1
	for i < n {
		if max < t[i].eprt {
			max = t[i].eprt
		}
		i = i + 1
	}
	return max
}

func minipk(t *tabLulusan, n int) float64 {
	var min lulusan
	var i int

	min = t[0]
	i = 1
	for i < n {
		if min.ipk > t[i].ipk {
			min = t[i]
		}
		i = i + 1
	}
	return min.ipk
}

func rataan(t *tabLulusan, n int) float64 {
	var jum float64
	var i int

	jum = 0
	i = 0
	for i < n {
		jum = jum + float64(t[i].semester)
		i = i + 1
	}
	return jum / float64(n)
}

func main() {
	var dataMHS tabLulusan
	var nMHS int
	var eprtTertinggi, ipkTerendah, rerataSemester float64

	isiData(&dataMHS, &nMHS)
	if nMHS > 0 {
		eprtTertinggi = maxeprt(&dataMHS, nMHS)
		ipkTerendah = minipk(&dataMHS, nMHS)
		rerataSemester = rataan(&dataMHS, nMHS)
		fmt.Printf("%.2f %.2f %.2f\n", eprtTertinggi, ipkTerendah, rerataSemester)
	}
}
