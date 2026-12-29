// Go 的 `math/rand` 包提供了[伪随机数](http://en.wikipedia.org/wiki/Pseudorandom_number_generator)生成器。

package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {

	// 例如，`rand.Intn` 返回一个随机的整数 n，且 `0 <= n < 100`。
	fmt.Print(rand.Intn(100), ",")
	fmt.Print(rand.Intn(100))
	fmt.Println()

	// `rand.Float64` 返回一个64位浮点数 `f`，且 `0.0 <= f < 1.0`。
	fmt.Println(rand.Float64())

	// 这个技巧可以用来生成其他范围的随机浮点数，
	// 例如，`5.0 <= f < 10.0`
	fmt.Print((rand.Float64()*5)+5, ",")
	fmt.Print((rand.Float64() * 5) + 5)
	fmt.Println()

	// 从 Go 1.20 开始，`math/rand` 包级函数使用的生成器默认在程序启动时
	// 自动设置随机种子。也可以用自己的种子创建独立的生成器，
	// 这里用当前时间的纳秒数作为种子。
	// 注意，对于想要加密的随机数，使用此方法并不安全，
	// 应该使用 `crypto/rand`。
	s1 := rand.NewSource(time.Now().UnixNano())
	r1 := rand.New(s1)

	// 调用上面返回的 `rand.Rand`，就像调用 `rand` 包中函数一样。
	fmt.Print(r1.Intn(100), ",")
	fmt.Print(r1.Intn(100))
	fmt.Println()

	// 用相同的种子创建两个生成器，按相同顺序调用它们，
	// 就能得到相同的随机数序列。
	s2 := rand.NewSource(42)
	r2 := rand.New(s2)
	fmt.Print(r2.Intn(100), ",")
	fmt.Print(r2.Intn(100))
	fmt.Println()
	s3 := rand.NewSource(42)
	r3 := rand.New(s3)
	fmt.Print(r3.Intn(100), ",")
	fmt.Print(r3.Intn(100))
}
