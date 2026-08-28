# Agent Note: leafgo 产品定位与演进边界

Status: proposed

## Problem

需要明确 leafgo 是「抄 Spring API」还是「用 Go 习惯解决同一类问题」，以及第一刀切在哪里，避免一上来做成巨型框架。

## Proposal

- 模块/仓名：**leafgo**。
- 解决 Spring 的问题域（组装、生命周期、可替换性、启动期失败），**不**追求 Java API 同构。
- 按生产框架方向演进；第一阶段只做 **Core IoC**，Boot/Web 等以后叠在 Core 上。
- Core 零业务假设；组装大于继承。

## Alternatives considered

- **完整复刻 Spring API / 包结构：** 与 Go 语法与惯用法冲突大，长期别扭 → 否决。
- **只做学习玩具、不追求生产演进：** 与「演化成生产框架」目标不符 → 否决。
- **第一版同时做 DI + Web + Boot：** 范围过大，边界不清 → 否决；改为先 Core。

## Acceptance criteria

- 站岗文与 [`docs/core-ioc.md`](../../../../docs/core-ioc.md) 写明定位与延后项。
- 实现阶段不偷加 Web/配置进 Core。

## Risks

- 「生产向」可能诱使过早加 Module/条件装配；需靠专篇延后清单与确认门约束。
