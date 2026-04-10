# TreeStore

TreeStore 是一个面向 Go 项目的、基于关系型数据库的树状 KV 存储库。  
当前 MVP 版本基于 GORM 实现，支持多级 Key、节点树组织、多版本值管理，以及显式切换“当前版本”。

## 核心特性

- 基于 GORM：可复用 GORM 的连接、事务和数据库驱动生态
- 树状 Key：支持 `a.b.c`、`app.config.payment.timeout` 这类任意层级 Key
- 节点建树：多级 Key 自动形成父子节点关系，便于按层级组织配置或业务数据
- 值可序列化：节点值支持任意可被 JSON 序列化的数据结构
- 多版本管理：每次 `Put` 都生成新版本，并维护版本号递增
- 当前版本切换：可将任意历史版本设置为当前版本，而不是强制使用最新版本
- 子节点索引：支持按父节点查询直接子节点

## 适用场景

- 分层配置中心
- 多租户配置管理
- 规则树/策略树存储
- 支持回滚的业务参数管理
- 基于数据库持久化的轻量级元数据管理

## 快速开始

### 1. 安装

当前发布地址为：

```bash
go get github.com/mamamiyear/treestore@latest
```

建议使用 Go `1.22` 及以上版本。

### 2. 创建一个 SQLite Store

```go
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	"github.com/mamamiyear/treestore/pkg/kv"
)

type Config struct {
	Timeout int    `json:"timeout"`
	Mode    string `json:"mode"`
}

func main() {
	ctx := context.Background()

	store, err := kv.NewSQLiteStore("treestore.db")
	if err != nil {
		log.Fatal(err)
	}
	defer store.Close()

	version, err := store.Put(ctx, "app.payment.config", Config{
		Timeout: 30,
		Mode:    "strict",
	})
	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("new version:", version)

	if err := store.SetCurrentVersion(ctx, "app.payment.config", version); err != nil {
		log.Fatal(err)
	}

	raw, currentVersion, err := store.Get(ctx, "app.payment.config")
	if err != nil {
		log.Fatal(err)
	}

	var cfg Config
	if err := json.Unmarshal(raw, &cfg); err != nil {
		log.Fatal(err)
	}

	fmt.Println("current version:", currentVersion)
	fmt.Println("config:", cfg)
}
```

## API 使用示例

### 写入新版本

`Put` 会始终创建一个新版本，并返回新版本号。

```go
version1, err := store.Put(ctx, "system.feature.search", map[string]any{
	"enabled": true,
	"weight":  10,
})

version2, err := store.Put(ctx, "system.feature.search", map[string]any{
	"enabled": true,
	"weight":  20,
})
```

此时：

- `version1 == 1`
- `version2 == 2`
- 当前版本不会自动切换到 `2`

### 设置当前版本

```go
if err := store.SetCurrentVersion(ctx, "system.feature.search", 1); err != nil {
	log.Fatal(err)
}
```

这意味着业务侧可以显式控制“哪个版本生效”，从而支持回滚、灰度切换和人工审核后生效。

### 读取当前版本

```go
raw, version, err := store.Get(ctx, "system.feature.search")
if err != nil {
	log.Fatal(err)
}

fmt.Println("current version:", version)
fmt.Println("value json:", string(raw))
```

注意：

- 如果节点存在但尚未设置当前版本，`Get` 会返回 `types.ErrNoCurrentVersion`

### 读取指定历史版本

```go
raw, err := store.GetVersion(ctx, "system.feature.search", 1)
if err != nil {
	log.Fatal(err)
}

fmt.Println(string(raw))
```

### 列出某个节点的所有版本

```go
versions, err := store.ListVersions(ctx, "system.feature.search")
if err != nil {
	log.Fatal(err)
}

for _, item := range versions {
	fmt.Println(item.Version, item.CreatedAt)
}
```

### 按父节点列出直接子节点

假设已经存在以下 Key：

- `app.payment.config`
- `app.payment.channel`
- `app.user.profile`

则可以这样列出 `app.payment` 的直接子节点：

```go
children, err := store.ListChildren(ctx, "app.payment")
if err != nil {
	log.Fatal(err)
}

for _, child := range children {
	fmt.Println(child.Name, child.Key)
}
```

输出结果类似：

```text
channel app.payment.channel
config app.payment.config
```

### 删除节点

```go
if err := store.Delete(ctx, "app.payment.config"); err != nil {
	log.Fatal(err)
}
```

当前 MVP 中：

- 仅允许删除没有直接子节点的节点
- 若节点仍有子节点，会返回 `types.ErrNodeHasChildren`

## Store 接口

当前 MVP 对外接口如下：

```go
type Store interface {
	Put(ctx context.Context, key string, value any) (uint64, error)
	Get(ctx context.Context, key string) (json.RawMessage, uint64, error)
	GetVersion(ctx context.Context, key string, version uint64) (json.RawMessage, error)
	ListChildren(ctx context.Context, key string) ([]Child, error)
	ListVersions(ctx context.Context, key string) ([]VersionInfo, error)
	SetCurrentVersion(ctx context.Context, key string, version uint64) error
	Delete(ctx context.Context, key string) error
	Close() error
}
```

## 安装要求

- Go `1.22+`
- 默认示例使用 SQLite
- 若复用现有 GORM 连接，可通过 `kv.NewGormStore(...)` 接入 MySQL、PostgreSQL、SQLite 等关系型数据库

## 错误说明

- `types.ErrInvalidKey`：Key 非法，例如为空或包含空层级片段
- `types.ErrNodeNotFound`：指定节点不存在
- `types.ErrVersionNotFound`：指定版本不存在
- `types.ErrNoCurrentVersion`：节点存在，但尚未设置当前版本
- `types.ErrNodeHasChildren`：节点存在子节点，当前不允许直接删除
- `types.ErrStoreClosed`：Store 已关闭
- `types.ErrWriteConflict`：并发写入时的版本竞争冲突，内部会自动重试；重试失败时才返回

## 数据模型说明

MVP 版本采用两张核心表：

- `kv_nodes`：保存逻辑节点、父子关系、当前版本和最新版本
- `kv_node_versions`：保存节点的各个版本值（JSON）

这种设计的优点是：

- 节点树结构清晰
- 版本历史与当前状态分离
- 便于后续扩展 namespace、审计字段、软删除和子树查询优化

## 当前 MVP 的边界

当前版本聚焦最小可用能力，暂未包含以下增强项：

- 自定义 namespace 对外配置入口
- 更丰富的查询条件与过滤能力
- 递归子树遍历
- 批量操作接口
- 更细粒度的并发锁策略
- 历史版本元数据（如操作者、备注、标签）

## 运行测试

```bash
go test ./...
```

## 许可证

MIT
