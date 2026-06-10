package main

import "fmt"

// Square 返回 n 的平方
func Square(n int) int {
	return n * n
}

// Cube 返回 n 的立方
func Cube(n int) int {
	return n * n * n
}

// Quartic 返回 n 的四次方
func Quartic(n int) int {
	return n * n * n * n
}

// Quintic 返回 n 的五次方
func Quintic(n int) int {
	return n * n * n * n * n
}

func main() {
	var n int
	fmt.Print("请输入一个整数: ")
	if _, err := fmt.Scan(&n); err != nil {
		fmt.Println("输入无效，请输入一个 int 类型的整数")
		return
	}

	fmt.Printf("%d 的平方是: %d\n", n, Square(n))
	fmt.Printf("%d 的立方是: %d\n", n, Cube(n))
	fmt.Printf("%d 的四次方是: %d\n", n, Quartic(n))
	fmt.Printf("%d 的五次方是: %d\n", n, Quintic(n))
}
