# Agent Note: 剩余 Core 符号命名确认

Status: proposed

## Problem

`InstanceHook`、阶段小接口、Lifecycle/Validator、Starter/Stopper、Scope 等曾为提案，需维护者确认后才能当已定 API。

## Proposal

维护者确认「命名没问题」，上述符号与已确认的 Container / Register / OnDemand / Descriptor 一并作为现行命名；详见 [`docs/core-ioc.md`](../../../../docs/core-ioc.md)「已确认命名」。

## Alternatives considered

- **继续用 BeanPostProcessor 作主名：** 未采纳；主名用 InstanceHook，文档可对标 BPP。
- **继续拖延清单：** 维护者已确认可开干 → 否决继续待定。

## Acceptance criteria

- 专篇「已确认命名」表含完整集合。
- 实现使用表内名称，新增符号仍走确认门。

## Risks

- 方法签名仍可能在实现中微调；签名变更若影响对外契约须再确认并更新专篇。
