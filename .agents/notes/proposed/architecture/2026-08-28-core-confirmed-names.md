# Agent Note: Core 已确认命名（Container / Register / OnDemand / Descriptor）

Status: proposed

## Problem

主门面、登记动词、延迟解析、登记描述的名字需见名知意，且须维护者确认后才能当已定 API。

## Proposal

已确认：

| 符号 | 含义 |
|---|---|
| `Container` | 主门面：登记 + 获取 + Start/Stop |
| `Register` / `RegisterAs` / `RegisterNamed`（方法族，具体签名待定） | 显式登记；不用 Provide |
| `OnDemand[T]` | 延迟解析；用时再向容器取 |
| `Descriptor` | 一条登记的描述（类型/名字/创建方式/scope 等） |

否决/不用：主门面 `App`（可选但未采用）；`Provide`；`Lazy`/`Provider` 作延迟类型名；`ComponentDef`/`Registration` 作描述名。

## Alternatives considered

- **App 作主门面：** 亦可，维护者选 Container。
- **Provide：** 不如 Register 直白 → 不用。
- **Lazy / Provider：** 见名知意不足或易混 → 改 OnDemand。
- **ComponentDef / Registration：** 维护者明确不好 → 改 Descriptor。
- **Binding / Blueprint / Offer：** 讨论中未采纳，采用 Descriptor。

## Acceptance criteria

- [`docs/core-ioc.md`](../../../../docs/core-ioc.md) 使用上述已确认名，并标明其余符号仍待确认。
- 实现不得再引入 Provide/Lazy/Provider/ComponentDef/Registration 作为对外主名。

## Risks

- `Descriptor` 在别的域也常见；靠包路径 `leafgo/core` 消歧。
