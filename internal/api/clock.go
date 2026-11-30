package api

import "time"

// timeNow 统一时间来源，便于测试替换。
// 注意：必须用闭包包裹，不能写 var timeNow = time.Now().Unix——
// 那会在包初始化时求值 time.Now() 并固定为方法值，时钟永久冻结。
var timeNow = func() int64 { return time.Now().Unix() }
