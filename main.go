package main

import "fmt"

func main() {
	TZ1()
	TZ2()
	TZ3()
}

func TZ1() {

	a := []int{5, 1, 2, 5}
	b := []int{4, 2, 5, 1, 1, 2}

	ma := make(map[int]int)
	sa := []int{}

	mb := make(map[int]int)
	sb := []int{}

	for i, v := range a {
		ma[v] = a[i]
	}
	for i, v := range b {
		mb[v] = b[i]
	}
	for i := range ma {
		sa = append(sa, ma[i])
	}
	for i := range mb {
		sb = append(sb, mb[i])
	}
	fmt.Println("TZ № 1: ", sa, sb)
}

func TZ2() {

	a := []int{5, 8, 1, 2, 5}
	b := []int{4, 2, 5, 1, 3, 3, 1, 2, 2, 3}
	ma := make(map[int]int)
	mb := make(map[int]int)

	result := []int{}

	for i, v := range a {
		ma[v] = a[i]
	}
	for i, v := range b {
		mb[v] = b[i]
	}

	for i, v := range ma {
		if v2, ok := mb[i]; ok && v == v2 {
			result = append(result, i)
		}
	}
	fmt.Println("TZ № 2: ", result)
}

func TZ3() {
	a := []int{5, 1, 2, 5}
	b := []int{4, 2, 5, 1, 1, 2}
	sab := []int{}
	mab := make(map[int]int)
	result := []int{}
	sab = append(sab, a...)
	sab = append(sab, b...)

	for i, v := range sab {
		mab[v] = sab[i]
	}

	for i := range mab {
		result = append(result, i)

	}
	fmt.Println("TZ № 3: ", result)
}
