package pipelinectx

import "context"

// Run строит конвейер из двух стадий: удвоение и суммирование.
// Конвейер должен останавливаться, если ctx отменён.
// Возвращает итоговую сумму и ошибку контекста при отмене.
func Run(ctx context.Context, nums []int) (int, error) {
	doubleCh := make(chan int)
	resultCh := make(chan int)
	go func() {
		defer close(doubleCh)
		for _, n := range nums {
			select {
			case doubleCh <- n * 2:
			case <-ctx.Done():
				return
			}
		}
	}()
	go func() {
		sum := 0
		for {
			select {
			case <-ctx.Done():
				return
			case n, ok := <-doubleCh:
				if !ok {
					select {
					case resultCh <- sum:
						return
					case <-ctx.Done():
						return
					}
				}
				sum += n
			}
		}
	}()
	select {
	case <-ctx.Done():
		return 0, ctx.Err()
	case result := <-resultCh:
		return result, nil
	}
}
