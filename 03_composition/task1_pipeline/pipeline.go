package pipeline

// Run строит конвейер из трёх стадий: квадрат, умножение на 2 и суммирование.
func Run(nums []int) int {
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)
	go func() {
		for _, n := range nums {
			ch1 <- n
		}
		close(ch1)
	}()
	go func() {
		for n := range ch1 {
			ch2 <- n * n
		}
		close(ch2)
	}()
	go func() {
		for n := range ch2 {
			ch3 <- n * 2
		}
		close(ch3)
	}()
	sum := 0
	for n := range ch3 {
		sum += n
	}
	return sum

}
