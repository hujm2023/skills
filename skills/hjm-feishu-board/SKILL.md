---
name: hjm-feishu-board
description: 在飞书文档或独立画板中新建、重构或美化可编辑原生飞书画板（架构图、部署图、数据流图、演进路线图/里程碑、方案对比图）。使用原生 OpenAPI raw 节点确保文字与方块一体移动、连线自动吸附，并提供文档内嵌亮色（1.3.1 风格）与独立展示深色（#1E222D）两套主题，交付前强制导图视觉验收。
---

# 个人飞书原生画板规范（hjm-feishu-board）

只通过 **飞书原生节点协议（`lark-cli whiteboard +update --input_format raw --overwrite`）** 生成和更新飞书画板，交付可直接二次编辑、视觉统一的工程图。

## 1. 原生可编辑铁律

- **文字内置于图形，禁止浮动覆盖层**：每个模块卡片、徽章、圆形节点或菱形节点都必须是单个 `composite_shape`，其标题、副标题与要点全部写入该图形自身的 `text` 与 `text.rich_text.paragraphs`。拖动或缩放方块时，文字必须 100% 随方块一体移动。
- **分区父子归属**：所有大区与泳道容器使用原生 `section`，内部卡片与分区标题通过 `parent_id` 挂载到所属 `section`（坐标为相对父容器坐标），拖动分区时内部元素整体移动。
- **连线原生吸附**：跨模块流向使用原生 `connector`，通过 `start.attached_object` / `end.attached_object` 绑定源/目标节点 ID，连线文案写入 `connector.captions.data`，拖动节点时连线与标签自动跟随拉伸。
- **不使用 SVG 导入作为最终方案**：`<whiteboard type="svg">` 会把卡片拆成空矩形与浮动文本框，破坏二次编辑体验。在文档新建画板占位时，先插入空占位块获取 `whiteboard token`，再立即用 `--input_format raw --overwrite` 写入原生节点。

## 2. 按语义选择图型（避免所有图都画成方块网格）

| 内容语义 | 目标图型 | 布局要点 |
| :--- | :--- | :--- |
| **系统架构 / 部署拓扑 / 跨区数据流** | 分层泳道 + 饱和实色组件卡 + 正交吸附连线 | 明确左→中→右或上→下主方向；跨区连线预留独立水平/垂直通道，不穿越卡片正文；维护归属徽章统一对齐各分区右上角 |
| **里程碑 / 演进路线 / 阶段规划** | 水平错落时间轴（Alternating Timeline） | 中心水平主轴串联圆形节点（`ellipse`），关键阶段切换处用菱形准入门槛（`diamond`）；详情卡用轻量化白底/浅色高亮描边卡上下交替排布，对侧配胶囊时间标签，以虚线短柄连接主轴 |
| **方案对比 / 冲突与解法** | 二列或三列对照流 | 左列问题/方案 A、中列冲突/取舍、右列解法/落点，横向对齐一一映射 |

## 3. 两套默认视觉主题

整篇文档内所有画板保持同一套视觉语言：

1. **文档内嵌亮色主题（默认，`1.3.1` 风格）**：适用于嵌入飞书技术方案正文的多张配图。外框白底（`#ffffff`）+ 清透浅色泳道（蓝 `#f0f5ff` / 绿 `#f1f9f2` / 暖橙 `#fff6ee` / 紫 `#f5f2ff`）+ 高饱和度实色组件卡（蓝 `#4e83fd`、绿 `#42b955`、紫 `#6e59f7`、青 `#15998e`、橙 `#e8911a`、灰 `#646a73`，白字）+ 绯红高亮卡（`#fde2e2` 填色 + `#f76964` 描边 + 深字）。
2. **独立展示深色主题（`#1E222D` 纯色底板）**：适用于独立现状架构页、汇报大图或用户要求非白/深色纯色背景时。最外层纯色深灰蓝大底板（`#1e222d`）+ 深色协调泳道（`#252b3b` / `#22304a` / `#332924` / `#1f332e` / `#28263b`）+ 亮色标题文字（`#f8fafc` / `#cbd5e1`）+ 高饱和度实色组件卡。

## 4. 构建与交付流程（含 OpenAPI 必守参数）

直接导入 [`scripts/native_board.py`](scripts/native_board.py) 中的 `NativeBoardBuilder` 生成 raw JSON，不再手拼底层字段。该构建器已固化以下飞书 OpenAPI 约束：

- 自定义 hex 色值必须显式设置 `fill_color_type: 1`、`border_color_type: 1`、`text_color_type: 1`（值为 `0` 会回退系统默认浅色）。
- `section` 节点禁止传 `border_color`（接口报错 `2890002`）。
- 凡 `text_background_color_type: 0`，必须附带 `theme_text_background_color_code: -1` 与 `theme_text_color_code: -1`。
- 圆形使用 `composite_shape.type = "ellipse"`（宽高相等），菱形使用 `"diamond"`，圆角矩形使用 `"round_rect"`。

执行闭环：

1. 用 `NativeBoardBuilder` 生成 raw JSON 文件。
2. 写入画板（`LARKSUITE_CLI_NO_UPDATE_NOTIFIER=1 LARKSUITE_CLI_NO_SKILLS_NOTIFIER=1`）：
   ```bash
   lark-cli whiteboard +update --as user --whiteboard-token <TOKEN> \
     --input_format raw --overwrite --source @<board_raw.json>
   ```
3. **强制导图视觉验收（不可跳过）**：
   ```bash
   lark-cli api GET /open-apis/board/v1/whiteboards/<TOKEN>/download_as_image \
     --as user -o preview.jpg
   ```
   用图像读取工具打开 `preview.jpg`，核验无文字裁切、无卡片越界、无连线穿卡、无深底黑字或浅底白字后方可交付；发现问题直接微调坐标或配色并重新导图复验。
