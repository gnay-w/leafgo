# Core IoC 现行契约

leafgo 先做进程内 IoC 内核。本文是 **Core 行为与能力边界** 的唯一正文；为什么/否决见 [`.agents/notes/`](../.agents/notes/README.md)。  
新增或重命名类型/接口/导出符号及能力命名须维护者确认（根 [`AGENTS.md`](../AGENTS.md) 确认门）。**已确认名称**见下节；其余为待确认提案，不得擅自定稿进实现。

## 已确认命名

| 名称 | 含义 |
|---|---|
| `Container` | 主门面：显式登记 + 获取 + `Start`/`Stop` |
| `Register*` | 登记方法族；具体签名随实现定稿 |
| `OnDemand[T]` | 延迟解析：需要时再向容器取 |
| `Descriptor` | 一条登记的描述 |
| `InstanceHook` | 实例生命周期钩子（对标 BPP；小接口组合） |
| `BeforeCreate` / `AfterCreate` / `BeforeInit` / `AfterInit` / `BeforeDestroy` / `AfterDestroy` | 钩子阶段 |
| `AfterAllSingletonsReady` | 全部非延迟单例就绪后 |
| `Lifecycle` / `Validator` | 启停、校验小接口 |
| `Starter` / `Stopper` | 业务对象 `OnStart` / `OnStop` |
| `Scope`：`Singleton` \| `Prototype` | 作用域 |

新增或重命名仍须走确认门（根 [`AGENTS.md`](../AGENTS.md)）。

## 定位

- 解决 Spring **问题域**（组装、生命周期、可替换实现、启动期失败），不抄 Java API。
- **组装大于继承**：小能力面组合，不搞大基类树。
- Core **零业务假设**（不知 HTTP、不知配置格式）。Boot / Web / Data 以后叠在 Core 之上，不得反向污染。

## 接线模型

- **显式注册**为主：谁进容器谁 `Register`；第一版不做包扫描。
- **构造函数（或工厂参数）是唯一组装点**；依赖 = 参数类型（含 `OnDemand[T]`）。
- 环依赖：默认启动失败；需要时用 `OnDemand` 破环。**暂不做** Spring 三级缓存。
- 反射/标签糖可作以后可选项，不得变成默认心智。

## 对外心智（门面分组）

- **注册与获取同一组能力**：主门面 **`Container`**，便于单包 import。
- 生命周期、启动校验、实例钩子是**可组合小接口**，由同一实现挂上；用户日常主要只碰 `Container`。
- 不把「只注册」与「只获取」拆成两套用户必须分别依赖的大门面。

## 生命周期阶段

1. 组装期：多次 `Register`、挂钩子。
2. `Start`：校验 → 物化所有**非延迟创建的单例** → Init（含可选 OnStart）→ 容器级「全部单例就绪」时机。
3. 运行期：按类型/名字 `Get`；可延迟创建的单例可在首次 `Get`/`OnDemand` 时物化。
4. `Stop`：Destroy（含可选 OnStop），逆序。
5. **`Start` 成功后冻结注册**；再 `Register` 必须失败。

建议：正式 `Get` 仅在 `Start` 成功之后。

## 作用域

| 概念 | 契约 |
|---|---|
| 单例（默认） | 一个 `Descriptor` 对应 Store 中最多一份；容器管理 Init/Destroy |
| 延迟创建的单例 | 仍是单例；`Start` 不创建，首次需要时创建（并发下只创建一次） |
| Prototype | 每次获取新建；`Start` 不批量创建；**不**自动走容器 Init/Destroy；单例构造依赖 prototype 时只注入**创建该单例当时**那一份；每次要新的须 `OnDemand` 再取 |

第一版不做 request/session 等自定义 Scope SPI。

## 启动校验

- 必有行为：缺依赖、冲突登记、按类型歧义、无 `OnDemand` 的环 → 失败且错误可读（含类型/名字与阶段）。
- 校验可组合为独立小能力；**默认由 `Start` 触发**（也可高级用法先单独跑）。

## 实例钩子（对标 BeanPostProcessor 族）

须覆盖实例生命周期各阶段（实现可用小接口组合，「实现了才调」）。主名为 **`InstanceHook`**。

阶段：`BeforeCreate` / `AfterCreate` / `BeforeInit` / `AfterInit` / `BeforeDestroy` / `AfterDestroy`；容器级：`AfterAllSingletonsReady`。

**Prototype** 只走 Create 相关钩子，不走 Init/Destroy 容器回调。  
钩子注册顺序即调用顺序。第一版不做改 `Descriptor` 的后置流水线、不做事件总线。

## 并发（方案 A）

| 阶段 | 约定 |
|---|---|
| 组装期 | 约定单 goroutine 组装（实现可加锁，不鼓励并行乱登记） |
| Start / Stop | 互斥；过程中禁止登记 |
| 已 Start | `Get` **并发安全**；延迟创建单例首次物化 single-flight |
| Stop 开始后 | **拒绝新的 Get**；与进行中 Get 的交接按「拒新」严格实现 |
| Prototype Get | 可并行；各实例独立；钩子若持全局状态由作者自负线程安全 |

## 错误

- 登记冲突、校验、创建、钩子失败 → 返回 `error`，不 panic（可另供 Must*）。
- `Start` 失败：已成功 Init 的单例尽量逆序 Stop；容器视为未启动。

## 明确延后

Module 分组、字段注入、三级缓存、事件总线、自定义 Scope SPI、包扫描、配置绑定、Web。完整方法签名与其余类型名须再确认。
