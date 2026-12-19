package gopher_fetch

import "fmt"

// 自定义可重试的错误类型
type retryError struct {
	// 出现错误的分片编号
	// 若设为0表示单线程下载任务
	order int
	// 下次重试的次数
	retryCount int
	// 错误原因
	reason string
}

// 表示可重试错误对象类型常量
var retryErrorType *retryError

// 实现error接口
func (e *retryError) Error() string {
	message := fmt.Sprintf("原因：%s，将进行第%d次重试...", e.reason, e.retryCount)
	if e.order > 0 {
		return fmt.Sprintf("分片%d出现错误！%s", e.order, message)
	}
	return fmt.Sprintf("单线程下载任务出现错误！%s", message)
}

// 任务重试逻辑
//
//   - order 任务的分片序号，单线程任务传入0即可
//   - retryCount 当前的重试次数，传入task内部状态属性指针，传入后会自动+1
//   - reason 重试原因
//   - e 原始错误
//
// 当未达到最大重试次数时，返回类型为retryError的错误对象，否则返回原始错误，原始错误视为中断任务
func taskRetry(order int, retryCount *int, reason string, e error) error {
	// 未到最大重试次数，返回重试错误
	if *retryCount < GlobalConfig.Retry {
		*retryCount++
		return &retryError{
			order:      order,
			retryCount: *retryCount,
			reason:     reason,
		}
	}
	// 否则，中断并返回错误
	return e
}