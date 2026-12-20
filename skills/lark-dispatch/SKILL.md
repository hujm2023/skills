---
name: lark-dispatch
description: 处理明确的飞书/Lark资源链接、内容与协作工作流，按正文、资源管理、应用或认证意图选择已安装 Lark CLI 子技能。
---

# Lark 入口

先遵循当前项目的 owner、用户指定的技能与已有授权。优先使用会话提供的实际技能路径；否则按 [catalog.json](catalog.json) 的候选路径查找，将 `~` 展开为当前用户主目录。只使用 catalog 中存在且可读的说明文件。优先读本入口 `.members/<子名>/INSTRUCTIONS.md`；旧安装可按 catalog 中的 `SKILL.md` 路径读取。同一真实路径不重复读取。若两个不同副本冲突，采用已有管理记录指定的来源，不擅自覆盖或合并。

只读取当前目标命中的子技能及其必要参考。目录登记不代表已经安装、已经启用或工具可执行；缺少所需技能、脚本或工具时说明具体缺口，不猜命令、不假装成功。此入口不会安装依赖、修改加载配置或复制供应商内容。

需要认证、scope或身份时读 `lark-shared`，其余步骤保留子技能的共享协议与参考链。链接路径用于识别资源种类，操作目标决定最终路由；不要把Wiki内容读取误路由成空间节点管理。

| 内容或资源目标 | 子技能 |
| --- | --- |
| Docx/Wiki正文、附件、文档内嵌资源 | `lark-doc` |
| 知识空间、节点组织/移动/复制、空间成员 | `lark-wiki` |
| 搜索/上传下载/导入/元数据/权限/独立评论 | `lark-drive` |
| 单元格、公式、工作表、图表 | `lark-sheets` |
| 多维表格/BaseApp | `lark-base` |
| 原生Markdown内容与版本；原生幻灯片 | `lark-markdown`；`lark-slides` |
| 已有画板读取、导出、编辑 | `lark-whiteboard` |

按名字找表格先定位资源，再按真实类型选sheets/base。文档正文的结构、表达与文风由项目文档 owner 或 `writing-dispatch` 负责，`lark-doc` 仅承担飞书平台读写、格式转换与资源落地，不取代正文写作。新建图形优先用户/项目指定的已安装飞书绘图技能，本入口不取代专用图形设计。

| 协作或工具目标 | 子技能 |
| --- | --- |
| 消息/群聊/卡片/按钮；用户或机器人身份解析 | `lark-im`；`lark-contact` |
| 日程/预约/忙闲/会议室；过去或进行中会议及产物 | `lark-calendar`；`lark-meeting` |
| 邮件；任务和清单；审批 | `lark-mail`；`lark-task`；`lark-approval` |
| OKR；本人考勤 | `lark-okr`；`lark-attendance` |
| 会议纪要汇总；指定日期日程和待办汇总 | `lark-workflow-meeting-summary`；`lark-workflow-standup-report` |
| 事件订阅/消费；妙搭/Spark应用开发管理 | `lark-event`；`lark-apps` |
| CLI配置/登录/身份/scope | `lark-shared` |
| 原生命令覆盖不了的OpenAPI；封装CLI Skill | `lark-openapi-explorer`；`lark-skill-maker` |

`lark-minutes`、`lark-note`、`lark-vc`、`lark-vc-agent` 保留为显式兼容入口；普通会议需求直接选 `lark-meeting`，不把四个入口全加载。只读请求不扩大为发送、发布或权限变更。具体操作承接用户已有授权，不为分发步骤重复确认。
