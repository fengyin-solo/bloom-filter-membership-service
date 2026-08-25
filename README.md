# Bloom Filter Service

一个纯 Go 标准库实现的布隆过滤器服务，零第三方依赖。

## 运行说明

```bash
cd origin
go run ./cmd/server
```

默认监听 `:8080`，可通过环境变量 `PORT` 或 `ADDR` 修改。

```bash
PORT=9090 go run ./cmd/server
```

## API 表格

### Filter 过滤器

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/filters | 创建过滤器 |
| GET | /api/filters | 列表（支持 status、keyword 筛选） |
| GET | /api/filters/{id} | 获取详情 |
| PUT | /api/filters/{id} | 更新 |
| DELETE | /api/filters/{id} | 删除 |
| POST | /api/filters/{id}/add | 向过滤器添加元素 |
| POST | /api/filters/{id}/contains | 查询元素是否存在 |
| POST | /api/filters/{id}/reset | 重置过滤器 |
| POST | /api/filters/{id}/transition | 状态流转 |
| GET | /api/filters/{id}/stats | 过滤器统计 |

### Hash Strategy 哈希策略

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/hash-strategies | 创建策略 |
| GET | /api/hash-strategies | 列表（支持 algorithm、keyword 筛选） |
| GET | /api/hash-strategies/{id} | 获取详情 |
| PUT | /api/hash-strategies/{id} | 更新 |
| DELETE | /api/hash-strategies/{id} | 删除 |

### Membership Query 成员查询记录

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/membership-queries | 创建记录 |
| GET | /api/membership-queries | 列表（支持 filter_id、exists、keyword 筛选） |
| GET | /api/membership-queries/{id} | 获取详情 |
| DELETE | /api/membership-queries/{id} | 删除 |
| POST | /api/membership-queries/batch-delete | 批量删除 |

### False Positive Record 误判记录

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/false-positives | 创建记录 |
| GET | /api/false-positives | 列表（支持 filter_id、keyword 筛选） |
| GET | /api/false-positives/{id} | 获取详情 |
| DELETE | /api/false-positives/{id} | 删除 |
| POST | /api/false-positives/batch-delete | 批量删除 |

### Capacity Plan 容量规划

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/capacity-plans | 创建容量规划 |
| GET | /api/capacity-plans | 列表（支持 filter_id 筛选） |
| GET | /api/capacity-plans/{id} | 获取详情 |
| DELETE | /api/capacity-plans/{id} | 删除 |
| POST | /api/capacity-plans/compute | 计算推荐参数 |

### Snapshot 快照

| 方法 | 路径 | 说明 |
|------|------|------|
| POST | /api/snapshots | 创建快照 |
| GET | /api/snapshots | 列表（支持 filter_id 筛选） |
| GET | /api/snapshots/{id} | 获取详情 |
| DELETE | /api/snapshots/{id} | 删除 |
| POST | /api/filters/{id}/snapshot | 导出快照 |

### Stats 统计

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | /api/stats/overview | 全局概览统计 |

## 布隆过滤器原理简述

布隆过滤器（Bloom Filter）是一种空间效率极高的概率型数据结构，用于判断一个元素是否可能属于某个集合。

- **数据结构**：一个长度为 m 的位数组（bit array）和 k 个独立的哈希函数。
- **添加元素**：将元素通过 k 个哈希函数映射为 k 个位置，将这些位全部置为 1。
- **查询元素**：同样计算 k 个哈希位置，若任意一位为 0，则元素一定不存在；若全为 1，则元素可能存在（有一定误判率）。
- **误判率**：不存在删除操作（或仅通过 Counting Bloom Filter 扩展支持），且随着元素增多误判率会上升。最优参数可通过预期元素数 n 和目标误判率 p 估算：
  - 位数组大小 m ≈ -n · ln(p) / (ln2)^2
  - 哈希函数数 k ≈ m/n · ln2
- **应用场景**：数据库查询缓存、URL 去重、推荐系统已读过滤等，可大幅减少对底层存储的无效查询。
