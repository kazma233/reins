# 子代理 marker 外壳收成单一构造点

- 日期：2026-12-13
- 状态：生效中
- 来源：2026-12-11 架构评审第 9 号候选（payload.type="subagent_started" 是前端 timeline-group 的分组契约，Go 侧却有三个生产点，一致性靠前端注释「三家 backend 格式一致」维系）
- 前置：[reader 引擎](2026-10-08-reader-engine.md) 的口径不变——pi 不进引擎、grokbuild 不迁引擎，各自只复用部件；本记录正是把「marker 外壳」变成被复用的部件

## 背景

同一份跨端契约有三个 Go 生产点：读取器引擎（五来源共用，经 marker shape 的 extras）、pi（与引擎逐字同构 + transcript_path 方言字段）、grokbuild（第三份 message 外壳，六 个方言字段内联）。改契约（比如加一个基底字段）要同步三处，漏一处前端分组就静默漂移；一致性没有任何测试钉住。

## 结论

- 新增 `internal/session/subagent_marker.go`：`subagentMarker` 参数体（messageID / eventID / sessionID / title / timestamp / extras / messageText）+ `message()` / `event()` 两个外壳构造。基底 payload（message 带 `type: "subagent_started"`，event 不带——三家现状一致）与缺省文案（`Sub-agent session: <title>\n<sessionID>`）只此一处；extras 经 mergePayload 并入两份 payload。
- 引擎、pi、grokbuild 的 marker 函数改为此构造器的适配器：引擎传 marker shape 的 id 方案与 extras，pi 传 transcript_path，grokbuild 传六个方言字段与 `messageText = title`（其入口行文案与另两家不同的现状保持）。
- 契约形状由 `subagent_marker_test.go` 直测（role/kind/block/payload.type 的有无/extras 并入/缺省文案），不再靠前端注释。
- `timeline-group.ts` 的注释改为指向唯一生产点。

## 明确不做

- pi 不进引擎、grokbuild 不迁引擎（既定决策）；不统一三家的 id 方案与文案方言。
- grokbuild 只有 message 外壳没有 event，维持现状，不为对称造 event。

## 影响面

- `internal/session/subagent_marker.go`（新增）、`reader_engine.go`、`pi.go`、`grokbuild.go` 改为适配器；`subagent_marker_test.go`（新增）。
- `frontend/src/features/sessions/timeline-group.ts` 仅注释更新。
- wire 面零变化：三家产出的字段与文案逐语义保持。
