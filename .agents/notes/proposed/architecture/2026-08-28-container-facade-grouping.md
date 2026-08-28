# Agent Note: Container 门面把注册与获取合成一组

Status: proposed

## Problem

若把 Registrar 与 Resolver 做成两套用户门面，显式注册型框架每次都要 import/理解两套抽象，摩擦大。

## Proposal

- 对外：**注册 + 获取同一组接口**（暂称主门面 Container），单包即可用。
- Lifecycle / Validator / BeanPostProcessor 等为**可组合小接口**，由同一实现挂上，不强迫用户拿第二个大门面才能 Get。
- 对内以后仍可拆 Registry/Store，但不逼用户依赖实现拆分。

## Alternatives considered

- **Registrar 与 Resolver 分作两个一等用户接口：** 对标清晰但用起来啰嗦 → 否决作对外默认。
- **仅提供 Get、注册藏在别包：** 与「必须显式注册」产品选择不一致 → 否决。

## Acceptance criteria

- 专篇写明「一组门面」心智；完整方法清单待命名确认后再定。

## Risks

- 主门面可能长胖；需靠小接口组合与确认门控制表面积。
