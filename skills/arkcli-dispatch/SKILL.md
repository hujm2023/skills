---
name: arkcli-dispatch
description: 处理明确的 BytePlus ModelArk、ArkCLI、Coding Plan 以及经 Ark 指定的 Seedream/Seedance 请求，按资源、推理、费用、认证或本机 CLI 管理选择已安装子技能。
---

# BytePlus ArkCLI 入口

先遵循当前项目的 owner、用户指定的技能与已有授权。优先使用会话提供的实际技能路径；否则按 [catalog.json](catalog.json) 的候选路径查找，将 `~` 展开为当前用户主目录。只使用 catalog 中存在且可读的说明文件。优先读本入口 `.members/<子名>/INSTRUCTIONS.md`；旧安装可按 catalog 中的 `SKILL.md` 路径读取。同一真实路径不重复读取。若两个不同副本冲突，采用已有管理记录指定的来源，不擅自覆盖或合并。

只读取当前目标命中的子技能及其必要参考。目录登记不代表已经安装、已经启用或工具可执行；缺少所需技能、脚本或工具时说明具体缺口，不猜命令、不假装成功。此入口不会安装依赖、修改加载配置或复制供应商内容。

先读 `arkcli-shared`，再选下表当前能力；共享协议负责产品隔离、调用前缀与升级策略。保持用户选择的产品、模型和租户；普通图片或音视频请求不自动改用BytePlus。

| 目标 | 子技能 |
| --- | --- |
| 公共模型查询/激活；自定义模型与cm-* | `arkcli-models`；`arkcli-custommodel` |
| 新建部署端点；管理已有端点 | `arkcli-deploy`；`arkcli-infer-endpoint` |
| 应用接入；账户资源/端点绑定 | `arkcli-onboard`；`arkcli-resources` |
| 数据集；mcj-*微调任务 | `arkcli-datasets`；`arkcli-train-finetune` |
| Managed Agent、会话、文件、技能和MCP | `arkcli-agent` |
| 开放式对话；固定格式识别/转写/理解 | `arkcli-chat`；`arkcli-understand` |
| 经Ark指定的图像/视频生成和任务查询 | `arkcli-gen` |
| 消耗/余额/席位用量；账单；单价 | `arkcli-usage`；`arkcli-billing`；`arkcli-pricing` |
| 套餐购买/续费/席位分配/密钥；IAM用户解析 | `arkcli-plans`；`arkcli-iam` |
| 官方资料/API契约；故障诊断 | `arkcli-docs`；`arkcli-doctor` |
| 登录/身份/过期；profile和默认资源 | `arkcli-auth`；`arkcli-profile` |
| Region/base URL/环境/更新模式；IDE与Coding Plan接入 | `arkcli-config`；`arkcli-helper` |
| 安装、刷新、卸载CLI技能 | `arkcli-connect` |
| 当前产品命令不能覆盖的action/原始请求 | `arkcli-api-explorer` |

端点与模型ID不能互换；用量、结算金额与单价是不同问题。更新/连接技能集仍由供应商安装器管理，不由本分发入口复制或接管。需要安装行为时读取当时安装器帮助和当前包实现；不假设同步工具能保住供应商官方同名项的本地修改。
