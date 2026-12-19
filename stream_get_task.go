package gopher_fetch

import (
	"errors"

	"gitee.com/swsk33/gopher-notify"
)

// StreamGetTask 用于不支持分片或断点续传的单线程流式下载任务
type StreamGetTask struct {
	// 继承基本任务对象
	baseTask
}

// NewStreamGetTask 构造函数
func NewStreamGetTask(url, filePath string) *StreamGetTask {
	return &StreamGetTask{
		baseTask{
			Url:           url,
			FilePath:      filePath,
			processFile:   "",
			isRecover:     false,
			TotalSize:     -1,
			DownloadSize:  0,
			taskDone:      false,
			retryCount:    0,
			statusSubject: gopher_notify.NewSubject[*TaskStatus](GlobalConfig.StatusNotifyDuration),
		},
	}
}

// 从单线程/多线程任务回退到流式下载任务
func fallbackToStreamTask(task *baseTask) *StreamGetTask {
	task.TotalSize = -1
	return &StreamGetTask{*task}
}

// 发送下载请求
func (task *StreamGetTask) fetchFile() error {
	// 每次下载前都重置文件
	e := task.createFile()
	if e != nil {
		return e
	}
	// 下载文件
	errorMessage, e := downloadFile(task.Url, task.FilePath, -1, -1, &task.DownloadSize, &task.taskDone,
		nil,
		func(addSize int64) {
			publishTaskStatus(&task.baseTask, 1, false)
		},
		func() {
			publishTaskStatus(&task.baseTask, 1, true)
		})
	// 出现错误视情况返回重试错误
	if e != nil {
		return taskRetry(0, &task.retryCount, errorMessage, e)
	}
	logger.Info("文件%s下载完成！\n", task.FilePath)
	return nil
}

// Run 启动单线程流式下载任务
func (task *StreamGetTask) Run() error {
	// 下载文件，失败视情况重试
	var e error
	for {
		e = task.fetchFile()
		if e != nil {
			// 如果是可重试错误则重试
			if errors.As(e, &retryErrorType) {
				logger.ErrorLine(e.Error())
				continue
			}
			// 否则返回错误
			return e
		}
		break
	}
	return nil
}