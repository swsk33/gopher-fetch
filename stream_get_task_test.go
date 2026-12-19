package gopher_fetch

import "testing"

const (
	streamUrl      = "https://github.com/swsk33/git-document/archive/refs/tags/3.2.0.zip"
	streamChecksum = "5cc6065bfbc1ba3bdad96671e428acc8f1e5969992a33bfc41283487f9ddc81b"
	streamFile     = "downloads/git-doc-3.2.0.zip"
)

// 测试新建流式任务
func TestNewStreamGetTask(t *testing.T) {
	task := NewStreamGetTask(streamUrl, streamFile)
	task.SubscribeStatus(DefaultProcessLookup)
	e := task.Run()
	if e != nil {
		t.Error(e)
	}
	ok, e := task.CheckFile(ChecksumSha256, streamChecksum)
	if !ok {
		t.Error("文件损坏")
	}
	if e != nil {
		t.Error(e)
	}
}

// 测试单线程任务回退至流式下载
func TestMonoTaskFallback(t *testing.T) {
	task := NewSimpleMonoGetTask(streamUrl, streamFile)
	task.SubscribeStatus(DefaultProcessLookup)
	e := task.Run()
	if e != nil {
		t.Error(e)
	}
	ok, e := task.CheckFile(ChecksumSha256, streamChecksum)
	if !ok {
		t.Error("文件损坏")
	}
	if e != nil {
		t.Error(e)
	}
}

// 测试多线程任务回退至流式下载
func TestParallelTaskFallback(t *testing.T) {
	task := NewSimpleParallelGetTask(streamUrl, streamFile, 2)
	task.SubscribeStatus(DefaultProcessLookup)
	e := task.Run()
	if e != nil {
		t.Error(e)
	}
	ok, e := task.CheckFile(ChecksumSha256, streamChecksum)
	if !ok {
		t.Error("文件损坏")
	}
	if e != nil {
		t.Error(e)
	}
}