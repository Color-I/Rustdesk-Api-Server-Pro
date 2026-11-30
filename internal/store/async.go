// Package store 提供异步写入队列：心跳/设备上报/审计等高频写操作
// 全部投递到后台 goroutine 落库，HTTP 请求路径零阻塞、毫秒级返回。
// 队列满时丢弃并计数（宁可丢一条心跳日志，也不能拖慢客户端）。
package store

import (
	"context"
	"log"
	"sync"
	"time"
)

type Job func()

// AsyncWriter 后台写入器。
type AsyncWriter struct {
	ch      chan Job
	dropped int64 // 因队列满而丢弃的条数（atomic 由内部统计，日志输出）
	mu      sync.Mutex
}

// NewAsyncWriter 创建并启动后台写入器，返回实例；ctx 取消时排空队列后退出。
func NewAsyncWriter(ctx context.Context, queueSize int) *AsyncWriter {
	if queueSize <= 0 {
		queueSize = 8192
	}
	w := &AsyncWriter{ch: make(chan Job, queueSize)}
	go w.run(ctx)
	return w
}

// Submit 非阻塞投递。队列满则丢弃（返回 false），绝不阻塞请求路径。
func (w *AsyncWriter) Submit(j Job) bool {
	select {
	case w.ch <- j:
		return true
	default:
		w.mu.Lock()
		w.dropped++
		w.mu.Unlock()
		return false
	}
}

func (w *AsyncWriter) run(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			// 排空剩余任务后退出
			for {
				select {
				case j := <-w.ch:
					safeRun(j)
				default:
					return
				}
			}
		case <-ticker.C:
			w.mu.Lock()
			if w.dropped > 0 {
				log.Printf("[async] 队列满丢弃写任务累计 %d 条", w.dropped)
				w.dropped = 0
			}
			w.mu.Unlock()
		case j := <-w.ch:
			safeRun(j)
		}
	}
}

func safeRun(j Job) {
	defer func() {
		if r := recover(); r != nil {
			log.Printf("[async] 写任务 panic: %v", r)
		}
	}()
	j()
}
