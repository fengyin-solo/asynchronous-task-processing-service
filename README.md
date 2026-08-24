# Task Queue 服务

基于 Go 标准库实现的任务队列后端服务。

## 运行方式

```bash
go run ./cmd/server
```

默认监听 `:8080`，可通过环境变量 `PORT` 或 `ADDR` 修改。

## API 列表

### Queue（队列）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/queues | 创建队列 |
| GET | /api/queues | 列表查询（支持 type/status/keyword 过滤） |
| GET | /api/queues/{id} | 获取队列详情 |
| PUT | /api/queues/{id} | 更新队列 |
| DELETE | /api/queues/{id} | 删除队列 |
| POST | /api/queues/{id}/pause | 暂停队列 |
| POST | /api/queues/{id}/resume | 恢复队列 |

### Task（任务）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/tasks | 创建任务（校验 QueueID 存在） |
| GET | /api/tasks | 列表查询（支持 queue_id/status/priority 过滤） |
| GET | /api/tasks/{id} | 获取任务详情 |
| PUT | /api/tasks/{id} | 更新任务 |
| DELETE | /api/tasks/{id} | 删除任务 |
| POST | /api/tasks/claim | 领取任务（pending→running） |
| POST | /api/tasks/{id}/success | 标记成功（running→succeeded） |
| POST | /api/tasks/{id}/fail | 标记失败（running→failed，超限转 deadlettered） |
| POST | /api/tasks/{id}/retry | 重试任务（failed→pending） |

### Consumer（消费者）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/consumers | 创建消费者 |
| GET | /api/consumers | 列表查询（支持 queue_id/status 过滤） |
| GET | /api/consumers/{id} | 获取消费者详情 |
| PUT | /api/consumers/{id} | 更新消费者 |
| DELETE | /api/consumers/{id} | 删除消费者 |
| POST | /api/consumers/{id}/heartbeat | 心跳更新 |
| POST | /api/consumers/{id}/online | 上线 |
| POST | /api/consumers/{id}/offline | 下线 |

### RetryPolicy（重试策略）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/retry-policies | 创建策略（同队列唯一） |
| GET | /api/retry-policies | 列表查询（支持 backoff_type/enabled 过滤） |
| GET | /api/retry-policies/{id} | 获取策略详情 |
| PUT | /api/retry-policies/{id} | 更新策略 |
| DELETE | /api/retry-policies/{id} | 删除策略 |

### DeadMessage（死信）

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/dead-messages | 创建死信 |
| GET | /api/dead-messages | 列表查询（支持 queue_id/reason 过滤） |
| GET | /api/dead-messages/{id} | 获取死信详情 |
| DELETE | /api/dead-messages/{id} | 删除死信 |
| POST | /api/dead-messages/{id}/replay | 重放回队列（生成新 Task） |

### Stats（统计）

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/stats/overview | 概览统计 |
| GET | /api/stats/tasks-by-priority | 按优先级分组统计任务数 |
