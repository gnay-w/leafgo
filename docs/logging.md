# 日志策略

本文件是 leafgo **怎么打日志** 的唯一正文（级别、内容、入口）。命令与门见 [`development.md`](development.md)。

## 选型

- 使用标准库 **`log/slog`**（级别、结构化字段、可替换 Handler）。
- **项目统一入口** [`internal/infra/log.go`](../internal/infra/log.go)：子系统调用 `infra.Debug` / `Info` / `Warn` / `Error`，**不**在 `Container` 等实现上再注入或持有 `*slog.Logger`。
- 进程启动可用门面 `core.WithLogger` → `infra.SetLogger`；未设置时用 `slog.Default()`。禁止业务里 `fmt.Println` / 无级别的乱打。
- 第一版不强绑 zap/logrus；若需对接，用 slog Handler 适配，不把第三方 API 泄漏进 Core 导出面。

## 级别（都要用）

| 级别 | 何时用（Core） |
|---|---|
| **Debug** | 登记一条 `Descriptor`、解析依赖边、创建/钩子进入与离开、单例命中缓存、`OnDemand` 触发、Prototype 新建、校验图遍历细节 |
| **Info** | 容器 `Start`/`Stop` 开始与成功结束；关键阶段边界（校验通过、非延迟单例物化完成、全部单例就绪）；对外可观察的生命周期里程碑 |
| **Warn** | 可恢复或值得注意但不致本次失败的情况（例如 Start 失败后的逆序清理中单个 Stopper 再失败、重复挂同一钩子被忽略等——具体列表随实现补进本文） |
| **Error** | 校验失败、创建失败、钩子失败、`Start`/`Stop`/`Get`/`Register` 契约失败；与返回的 `error` 同时出现，日志不替代 error 返回 |

不使用「只有 Error、其它全关」的默认策略；默认应能通过级别筛出 **详细轨迹（Debug）** 与 **里程碑（Info）**。

## 默认详细度

- 默认 Logger：至少输出 **Info 及以上**（Info / Warn / Error），保证启停与失败可读。
- **Debug 默认关闭**（Handler 级别过滤）；排障时把级别调到 Debug，即可看到登记/解析/钩子进出等细轨迹。
- 需要「默认就很细」的环境（本地开发）可在进程启动时用 `core.WithLogger` 传入 `Level=Debug` 的 Logger。

## 字段约定（结构化）

失败与关键路径尽量带稳定键（名称可再确认，语义固定）：

- `component`：如 `container`
- `op`：如 `register` / `validate` / `create` / `start` / `stop` / `get` / `hook`
- `phase`：如 `before_create` / `after_init`（钩子与生命周期）
- `type` / `name`：涉及的类型与限定名（若有）
- `err`：失败时附带错误

消息用短英文或中文均可，但**同一 op 保持稳定**，便于检索；详细上下文放属性，不塞成长散文。

## 与错误、测试的关系

- 日志 **不替代** `error` 返回；调用方仍以 error 为准。
- 测试可通过 `core.WithLogger` 换成记录型 Handler：断言某 `op`+级别曾出现，或关键字段存在；避免对整句文案脆匹配。
- 并发路径打日志须可接受；不得因日志引入死锁（不在持锁时同步打到可能重入容器的 Handler）。

## 明确不做（第一阶段）

- Core 内写死文件切割/上报远端
- 用日志代替指标（metrics 另议）
- 在成功的高频 `Get` 热路径默认打 Info（热路径用 Debug，避免刷屏）
