# Dev Turbo 设计规范 — 「通透石墨 · 黑白灰」

## 1. 设计立意

一台**安静运转、细节顺滑的本地开发仪器**：完全单色的黑白灰界面，主色即墨色
（浅色模式近黑 `#1a1a1e`，暗色模式近白 `#ececee`）。层次靠**画布与面板的明度差 +
发丝边框**表达，不做「卡片套卡片」的多层框线，不做彩色装饰。仅保留功能性的
语义反馈色（成功/警告/危险）与 HTTP 方法约定色。

- 简约：一处信息只用一种灰度权重表达，图标芯片一律灰阶/墨色；工具栏分组直接落在画布上，不再套外层卡片
- 大气：generous 留白、统一 12px 面板圆角与 8px 控件圆角、真实的字重层级、克制的微动效
- 签名元素：首页等宽 tabular 大时钟 + 顶栏墨色涡轮标（悬停缓慢旋转）

## 2. 色彩系统

### 主色：墨（无色相）
| Token | Light | Dark |
|---|---|---|
| primary | `#1a1a1e` | `#ececee` |
| primary-strong（hover） | `#000000` | `#ffffff` |
| on-primary（主按钮文字） | `#ffffff` | `#17171a` |
| primary-light-9（激活底） | `#efeff1` | `#26262b` |
| primary-light-8 | `#e4e4e7` | `#2f2f35` |
| primary-light-7 | `#d3d3d7` | `#3d3d44` |

> 主按钮 = 墨底白字（浅色）/ 白底墨字（暗色）；链接、激活态、聚焦环
> 全部用墨色，不引入任何色相。

### 中性色：石墨
| Token | Light | Dark | 用途 |
|---|---|---|---|
| bg | `#f5f5f7` | `#0e0e11` | 主画布底色 |
| surface | `#ffffff` | `#18181c` | 面板、卡片、顶栏、侧栏 |
| surface-secondary | `#f7f7f9` | `#202025` | 次级填充、展开详情底 |
| surface-hover | `#f0f0f3` | `#26262c` | 导航/图标悬停底 |
| border | `#e6e6ea` | `#2c2c33` | 面板外框线 |
| border-light（发丝线） | `#efeff2` | `#222228` | 顶栏、侧栏、标题区分隔线 |
| text-primary | `#18181b` | `#f2f2f4` | 主文字 |
| text-secondary | `#5f5f69` | `#a0a0a8` | 次文字 |
| text-tertiary | `#9c9ca6` | `#777781` | 辅助/眉题文字 |

### 语义反馈色（仅功能性使用，不做装饰）
- Success: `#0e9f6e` / dark `#3ab586`
- Warning: `#d97706` / dark `#e0994f`
- Danger: `#dc2626` / dark `#e5564e`
- Info: 石墨 `#6e6e77` / `#8b8b93`

> 所有颜色必须走 `--app-*` CSS 变量；Element 变量在 `style.css` 中对齐
> （注意保持 main.ts 中 element 样式先于 style.css 引入）。Element 的
> `light-N` 在暗色下必须向底色混合，显式覆盖，防止浅色值漏进暗色。

## 3. 排版

- 字体：系统栈（macOS SF Pro / Windows Segoe UI / PingFang SC），提供真实字重
- 等宽：`--app-font-mono`，用于时钟、代码、哈希值、统计徽标等"仪器读数"，
  一律 `font-variant-numeric: tabular-nums`
- 层级：页面题 19px/600（首页题名 32px/700）；区块题 14px/600；正文 14px/400；
  辅助 12–12.5px；眉题 11px 配 0.1em 字距

## 4. 代码高亮：灰阶四步

用灰度深浅区分 token，不用色相：
- Light: key `#1a1a1e` / bool `#3d3d44` / string `#52525a` / number `#8a8a92`
- Dark: key `#f2f2f4` / bool `#c9c9cd` / string `#a0a0a8` / number `#6d6d75`

## 5. 圆角 / 阴影

- 圆角：卡片面板统一 12px（`--app-radius-lg`），按钮与输入框 8px，小胶囊 6px，工具图标芯片 10px，弹窗 16px
- 静态面板不用阴影，靠 1px 边框 + 画布明度差分层
- 阴影只出现在两处：浮层（`--app-shadow-md` / `--app-shadow-lg`）与卡片悬停抬升
  （`--app-shadow-hover`）

## 6. 动效（小动效）

统一缓动：`--app-ease-out: cubic-bezier(0.22, 1, 0.36, 1)`，弹性点缀 `--app-ease-spring`。
时长：fast 180ms / 常规 260ms / 入场 380–460ms。

- **路由切换**：`page` 过渡为**纯透明度交叉淡入**（220–240ms），不做位移，避免与页面内部入场叠加出双重位移
- **页面入场**：工具页标题区/页面根或首页各区块用 `app-fade-up`（位移 8px + 淡入），首页工具卡按 `--i` 每张递增 24ms 错落入场；**必须用 `backwards` 填充，禁止 `forwards`/`both`**（否则覆盖 hover transform）
- **悬停反馈**：首页工具卡抬升 -3px + 图标芯片墨色反色 + 箭头滑入；顶栏品牌涡轮悬停旋转 180°
- **按压与状态反馈**：按钮 `:active` 缩放 0.97；复制按钮成功后变对勾并做一次弹性 pop（1.5s 恢复）；主题图标旋转缩放切换；展开箭头旋转 180°；弹窗上浮 12px + 轻微缩放，遮罩 3px 磨砂
- 所有动效受全局 `@media (prefers-reduced-motion: reduce)` 兜底

## 7. 布局与共享组件原语（全站统一，禁止各页另起炉灶）

所有共享原语定义在 `src/style.css` 末尾，模板直接引用 class，不在 scoped style 里重写它们的颜色、圆角或阴影：

- **控件尺寸**：按钮/输入框默认高 32px（圆角 8px，字号 13px）；`size="small"` 高 28px；`size="large"` 高 36px；文本按钮 `is-text` 为次要灰字 + 悬停浅灰底
- **按钮间距**：全局已取消 `.el-button + .el-button` 的 12px 外边距，**必须由父容器 flex `gap` 控制间距**：组内 8px（`.tool-bar-group`），组间 12px（`.tool-bar`），工具栏本身透明直接落在画布上（`margin-bottom: 16px`），不套外框卡
- **主按钮唯一性**：每个操作区最多一个墨底主按钮（`.el-button--primary`）给核心动作（美化、编码、生成、发送）；其余用默认白底按钮或 `is-text` 次要按钮，不要满屏黑块
- **分段控制器**（所有模式切换唯一标准样式）：自定义按钮用 `.seg-bar` + `.seg-item`（`.active`），Element 用全局已统一映射的 `el-radio-group`；轨道为 `--app-seg-track`（浅色 `#efeff1` / 暗色内凹 `#101014`），滑块 `--app-seg-thumb`，总高严格 32px（24px 滑块 + 6px 内边距 + 2px 边框），与按钮完全等高
- **小胶囊标签**：预设、正则标志位用 `.chip`（高 26px，1px 细边框，`.active` 为浅墨底而非黑底）
- **面板（双栏/列表首选）**：`.panel`（12px 白卡 + 1px 细边框 + overflow hidden）+ `.panel-head`（固定 min-height 44px + 底部发丝线，标题 `.panel-title` + 右侧 `.panel-actions`）+ `.panel-body`；统计徽标 `.stat-chip` 放在标题栏内，保证左右两栏标题栏严格等高对齐
  - 面板内撑满输入框用 `.panel-fill-input`，固定行数自适应高度输入框用 `.panel-auto-input`（两者均去掉自身边框和背景，由面板统一承担边框，聚焦时 `.panel-focus:focus-within` 高亮边框）
  - 面板内代码展示用 `.panel-code`（mono 13px / 1.65）
- **结果高亮卡**（Hash 主摘要、时间主结果、最新密码/UUID）：`.hero-card` + `.hero-card-head`（标签 + 复制按钮同行，不绝对定位叠字）+ `.hero-card-value`（mono 18px/600）+ `.hero-card-meta`
- **数据行列表**（格式列表、字段列表）：`.rows-card` 容器内放 `.data-row`（min-height 44px、底部 `border-light` 发丝线、末行无线）+ `.data-label`（96px 辅助色）+ `.data-value`（mono 13px）
- **页头与页边距**：ToolPage 与密钥页统一 `padding: 24px 28px`、标题区 38px 图标芯片 + 19px/600 题名 + 12.5px 描述 + `border-light` 发丝线；首页同样 `padding: 24px 28px`
- **弹窗**：根节点 `.el-dialog` 设 `padding: 0`，header / body / footer 各自控制内边距，使 `border-light` 分隔线通栏到边；footer 为 flex `justify-end` + `gap: 8px`；不在业务弹窗 scoped style 里重写输入框/单选组/底部按钮外观
- **原生 button 全局规则**：全局 `button` 选择器只设 `font-family` 和 `cursor`，绝不写 `background-color` / `border` / `color`，避免高特异性裸标签规则污染 Element 内部按钮或自定义胶囊

## 8. 品牌标与应用图标

- 标志：涡轮叶轮（Turbo 的本义）——7 片主叶 + 7 片分流短叶，轮毂带轴孔。
  与界面同一套灰度：墨底 `#1a1a1e`（浅色主色）+ 近白叶轮 `#ececee`（暗色主色），
  无渐变；顶栏芯片内直接反色填充
- 源文件 `build/logo.svg`，底板按 macOS 图标网格（824/1024，圆角 185.4）；
  渲染为 `build/appicon.png` 后由 `wails3 task common:generate:icons` 派生 icns / ico
- 小尺寸（顶栏品牌标，≤ 24px）用简化版：去掉分流短叶的 7 叶叶轮（`BrandMark.vue`）

## 9. 禁止

- 不要引入任何色相做装饰（蓝/紫/绿/琥珀图标芯片一律禁止；HTTP 方法色与语义状态色除外）
- 不要给静态平面卡片加阴影，不要「外白卡套内白卡」再用 16px 大圆角叠加
- 不要 hardcode 颜色（一律走 `--app-*` 变量，语义反馈色除外）
- 不要用 `forwards`/`both` 给带 hover transform 的元素做入场动画
- 不要在 scoped style 里写全局 `html.dark` 覆盖，用 CSS 变量；写全局原生 `button` 样式时用 `:not([class*="el-"])` 避开 Element 内部按钮
