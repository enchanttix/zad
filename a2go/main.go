package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"
)

func z1() {
	var hello string
	hello = "Hello world"
	fmt.Println(hello)
}

func z2() {
	arr := [5]int{1, 2, 6, 4, 7}
	fmt.Println(arr)
	sl := arr[:]
	fmt.Println(len(sl))
	fmt.Println(cap(sl))
	fmt.Println(sl)
	slices.Sort(sl)
	fmt.Println(sl)
	fmt.Println(arr)
}

/*func z3() {
var num int
arr := [5]int{1, 2, 6, 4, 7}
fmt.Println(arr)
sl := arr[:]
mp := make(map[int]bool)
for i := 0; i < len(sl); i++ {
	mp[i] = true
}
/*fmt.Print(mp)
fmt.Fscan(os.Stdin, &num)
for i := 0; i < len(mp); i++ {
	if mp[num]
}*/

func z4() {
	var (
		name  string
		count int
	)

	fmt.Print("введите строку\n")
	fmt.Fscan(os.Stdin, &name)
	fmt.Println(name)
	fmt.Println(len(name))
	r := []rune(name)
	for i := 0; i < len(r); i++ {
		fmt.Printf("%c ", r[i])
	}
	fmt.Print("\n")

	for index, char := range name {
		fmt.Printf("%c %d\n", char, index)
		count++
	}
}

func z5() {
	var (
		name  string
		new   string
		count int
	)
	count = 1
	//var st strings.Builder
	fmt.Print("введите строку\n")
	fmt.Fscan(os.Stdin, &name)
	fmt.Println(name)
	r := []rune(name)
	for i := 0; i <= len(r); i++ {
		if i < len(r)-1 && r[i] == r[i+1] {
			count++
		} else {
			new += string(r[i]) + strconv.Itoa(count)
			count = 1
		}
	}
	fmt.Println(new)
}

func z6() {
	var (
		name string
		new  string
	)
	fmt.Print("введите строку для анаграммы\n")
	fmt.Fscan(os.Stdin, &name)
	fmt.Print("введите анаграмму\n")
	fmt.Fscan(os.Stdin, &new)
	if len(name) != len(new) {
		fmt.Println("не анаграмма\n")
		return
	}
	if name == new {
		fmt.Println("не анаграмма\n")
		return
	}
	r1 := []rune(name)
	r2 := []rune(new)
	slices.Sort(r1)
	slices.Sort(r2)
	if string(r1) == string(r2) {
		fmt.Println("анаграмма\n")
		return
	} else {
		fmt.Println("не анаграмма\n")
		return
	}
}

func main() {
	z6()
}
