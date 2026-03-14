# Go 函数 Demo

## 简介

演示 Go 语言中函数的定义、调用、返回值和高阶函数（闭包）。

## 基本原理

Go 函数支持多返回值、命名返回值、可变参数。高阶函数和闭包是 Go 函数式编程的基础。

## 启动和使用

### 环境要求
- Go 1.21+

### 安装和运行

```bash
cd go-functions-demo
go run main.go
```

## 教程

### 函数定义

```go
// 无返回值
func sayHello() {
    fmt.Println("Hello!")
}

// 有参数和返回值
func add(a, b int) int {
    return a + b
}

// 多返回值
func split(sum int) (x, y int) {
    x = sum * 4 / 9
    y = sum - x
    return
}
```

### 可变参数

```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums {
        total += n
    }
    return total
}
```

### 闭包

```go
func counter() func() int {
    count := 0
    return func() int {
        count++
        return count
    }
}
```

### 要点

1. Go 函数可以返回多个值
2. 命名返回值让代码更清晰
3. 闭包可以捕获外部变量
