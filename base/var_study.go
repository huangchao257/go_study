package base

import "fmt"

// 全局变量 放在方法外 只能使用var声明
var sysName = "study"

// 多变量声明
var (
	dev  = "dev"
	test = "test"
)

// 常量 跨包访问首字母大写
const Prod = "prod"

//sysName := "study"

func printlnVar() {
	// 先声明 再赋值
	var name string
	name = "hello work"
	fmt.Println(name)

	// 声明并赋值
	var name1 string = "hello work 1"
	fmt.Println(name1)

	// 省略类型，编译器推断
	var name2 = "hello work 2"
	fmt.Println(name2)

	// 简短声明 短声明符号
	name3 := "hello work 3"
	fmt.Println(name3)

	// 多变量
	var num1, num2 = 1, 2
	fmt.Println(num1, num2)

	fmt.Println(dev, test)

	fmt.Println(Prod)
}
