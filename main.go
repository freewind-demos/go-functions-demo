package main

import "fmt"

// 演示函数的基本定义和调用

// 无参数无返回值的函数
func sayHello() {
	fmt.Println("Hello!")
}

// 有参数的函数
func greet(name string) {
	fmt.Printf("你好, %s!\n", name)
}

// 有多个参数和返回值的函数
func add(a int, b int) int {
	return a + b
}

// 命名返回值函数（可以提前返回）
func split(sum int) (x, y int) {
	x = sum * 4 / 9
	y = sum - x
	return // 直接返回命名返回值
}

// 可变参数函数
func sum(nums ...int) int {
	total := 0
	for _, n := range nums {
		total += n
	}
	return total
}

// 函数作为参数（高阶函数）
func applyOperation(a, b int, op func(int, int) int) int {
	return op(a, b)
}

// 闭包函数
func counter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}

func main() {
	// 基本函数调用
	sayHello()
	greet("张三")

	// 使用返回值
	result := add(10, 20)
	fmt.Printf("10 + 20 = %d\n", result)

	// 接收多个返回值
	x, y := split(17)
	fmt.Printf("split(17): x=%d, y=%d\n", x, y)

	// 可变参数
	fmt.Printf("sum(1,2,3,4,5) = %d\n", sum(1, 2, 3, 4, 5))
	fmt.Printf("sum() = %d\n", sum())

	// 函数作为参数
	multiply := func(a, b int) int {
		return a * b
	}
	fmt.Printf("applyOperation(3, 4, multiply) = %d\n", applyOperation(3, 4, multiply))

	// 使用闭包
	counter1 := counter()
	fmt.Printf("counter1(): %d\n", counter1()) // 输出 1
	fmt.Printf("counter1(): %d\n", counter1()) // 输出 2
	fmt.Printf("counter1(): %d\n", counter1()) // 输出 3

	// 另一个独立的计数器
	counter2 := counter()
	fmt.Printf("counter2(): %d\n", counter2()) // 输出 1
}
