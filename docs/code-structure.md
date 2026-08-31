# 代码结构与命名

本文件是 leafgo **包目录、接口/实现区分、对外暴露方式** 的唯一正文。注释细则见 [`comments.md`](comments.md)；IoC 行为见 [`core-ioc.md`](core-ioc.md)。

## 对外硬约束

- **调用方只依赖接口**（及 `core` 门面上的 `New*` / 包级泛型辅助如 `Get`）。
- **实现类型不导出到仓外**（放在 `internal/`）；禁止业务代码依赖 `internal/...`。
- 默认实现可替换：只要满足 `core/api` 中的接口，即可另写实现并由门面 `New*` 装配。

## 目录（标准拆法）

```text
core/                      # 对外薄门面：Package core …；New* 返回 api 接口
  doc.go
  new.go                   # New → api.Container；WithLogger → infra
  get.go                   # 包级泛型 Get，入参 api.Resolver（若需要）

core/api/                  # 仅接口与必要的纯类型（无业务实现）
  container.go
  registrar.go
  lifecycle.go
  resolver.go
  hooks.go
  …                        # 不用包名 interface

internal/infra/            # 项目级基础设施（非某一实现私有）
  log.go                   # 统一 slog 入口

internal/core/             # 实现；按「实现产品」分子目录
  container/               # 默认实现：同包多文件（见下）
  …                        # 未来其它实现：如 simple/、readonly/ 等
```

测试镜像：`test/core/`、`test/core/api/`、`test/internal/core/container/` 等（黑盒优先测 `core` + `core/api` 行为）。

依赖方向（禁止反向）：

```text
core（门面） → internal/core/<实现> → core/api
core（门面） → internal/infra          # 如 WithLogger
internal/core/<实现> → internal/infra  # 打日志等
应用代码     → core、core/api
```

## 产品包内怎么拆（dig 式）

默认实现等**产品包**：**同包多文件，按操作/阶段拆**；可变状态集中在组合根类型（如 `Container`）上，同包内直接读写字段是常态（对齐 dig；Spring 则是状态在 BeanFactory 主体上）。  
单条定义可单独 type（如 `registration` ≈ BeanDefinition）。  
**不要**为每个字段再抽 `gate`/`registry` 假所有者，也**不要** `./register.go` + `register/register.go` 双层。  
项目共用能力（日志）进 **`internal/infra`**。

| 规则 | 含义 |
|---|---|
| 状态在组合根 | `mu` / `state` / `byType` / `order` 等挂在 `Container`（或将来确有必要的一层 Scope） |
| 按操作分文件 | `register.go` / `resolve.go` / `lifecycle.go`…，避免单文件过大 |
| 定义对象可独立 | 一条登记/BeanDefinition 用独立 type + 文件 |
| 日志 | 只走 `internal/infra`；实现不注入/不持有 Logger |
| 对外不变 | 应用只依赖 `core` / `core/api` |

why / 对照 Spring·dig 见 [`.agents/notes/implemented/architecture/2026-08-31-container-dig-style-layout.md`](../.agents/notes/implemented/architecture/2026-08-31-container-dig-style-layout.md)。

## 接口 vs 实现：怎么区分

| 层 | 规则 | 例子 |
|---|---|---|
| 接口 | **能力/角色名**；放 `core/api`；不用 `I` 前缀、不用 `Impl`/`Interface` 后缀 | `Registrar`、`Lifecycle`、`Validator`、`Resolver` |
| 组合门面接口 | 对外「一整颗 IoC」也是接口，仍放 `api` | `api.Container`（嵌入登记+生命周期+校验等） |
| 实现 | **具体产品名**；放 `internal/core/<产品>/` | 默认：`internal/core/container`；其它：`internal/core/simple` |
| 实现结构体 | 与产品目录一致、见名知意；**不必**叫 Container | `container.Container`；或 `simple.Engine`、`readonly.Snapshot` 等，只要实现 `api.Container`（或子集接口） |

一眼区分三招：

1. **名字**：接口像角色（能干什么），实现像东西（是什么产品）。  
2. **位置**：`core/api` = 契约；`internal/core/<产品>` = 实现。  
3. **用法**：变量类型写 `api.Container`；只有 `internal` 与 `core.New*` 知道具体结构体。

### 若实现类不是 Container

完全允许。例如：

```text
internal/core/simple/engine.go     → type Engine struct{…}  实现 api.Container
core/new_simple.go                 → func NewSimple() api.Container
```

- 接口名不变（`api.Container` / `api.Registrar`…）。  
- 实现目录与类型用**产品自己的名字**，不要硬叫 Container。  
- 门面用不同 `New*` 区分默认实现与其它实现。

## 已确认的对外接口集合

| 接口 | 职责 |
|---|---|
| `api.Registrar` | `Register*`、挂钩子等登记期能力 |
| `api.Lifecycle` | `Start` / `Stop` |
| `api.Validator` | `Validate` |
| `api.Resolver` | 供按类型解析实例（支撑包级 `Get[T]`） |
| `api.Container` | 组合门面：至少嵌入上述对外能力（具体嵌入列表以实现为准，变更须确认） |
| 钩子小接口 | 仍在 `api`（或 `api` 下 hooks 文件）：`BeforeCreate` 等 |

`Get[T]` 保留为 **`core` 包级函数**，入参使用 `api.Resolver`（或 `api.Container`），因泛型方法不宜塞进接口。

## 命名其它约束

- 包名、类型名、接口名见名知意，禁止 `Mgr`/`Ctl` 这类过度缩写。  
- 实现内可拆私有函数；多步骤编排函数只负责调用阶段函数。  
- 新接口/新实现产品名仍走根 AGENTS **确认门**。

## 注释与骨架（摘要）

- 包注释必须以 `Package <name> …` 开头（可中文续写）。  
- 文件头、符号、参数说明见 [`comments.md`](comments.md)。  
- **骨架生成 + lint**：用 `go generate`/脚本为缺注释符号生成中文骨架，再以 lint/门禁拒绝「空骨架未改」或「缺注释」（工具路径在 [`development.md`](development.md) 落地后补全）。
