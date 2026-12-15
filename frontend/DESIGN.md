# Dev Turbo 设计规范 — 「纯石墨 · 黑白灰」

## 1. 设计立意

一台**安静运转的本地开发仪器**：完全单色的黑白灰界面，主色即墨色
（浅色模式近黑 `#1a1a1e`，暗色模式近白 `#ececee`）。层次靠发丝边框
与留白表达，不靠阴影，不做彩色装饰。仅保留功能性的语义反馈色
（成功/警告/危险）与 HTTP 方法约定色。

- 简约：一处信息只用一种灰度权重表达，图标芯片一律石墨底
- 大气：generous 留白、收紧的圆角、真实的字重层级、克制的动效（只有颜色/透明度过渡）
- 签名元素：首页等宽 tabular 大时钟——工具箱的第一屏是一台仪器，不是横幅

## 2. 色彩系统

### 主色：墨（无色相）
| Token | Light | Dark |
|---|---|---|
| primary | `#1a1a1e` | `#ececee` |
| primary-strong（hover） | `#000000` | `#ffffff` |
| on-primary（主按钮文字） | `#ffffff` | `#17171a` |
| primary-light-9（激活底） | `#ededee` | `#262629` |
| primary-light-8 | `#e0e0e2` | `#2e2e31` |
| primary-light-7 | `#cfcfd1` | `#3a3a3d` |

> 主按钮 = 墨底白字（浅色）/ 白底墨字（暗色）；链接、激活态、聚焦环
> 全部用墨色，不引入任何色相。

### 中性色：石墨
| Token | Light | Dark |
|---|---|---|
| bg | `#f4f4f5` | `#111113` |
| surface | `#ffffff` | `#18181b` |
| surface-secondary | `#fafafa` | `#1f1f23` |
| border | `#e5e5e8` | `#303034` |
| border-light（发丝线） | `#f0f0f2` | `#232326` |
| text-primary | `#1a1a1e` | `#f2f2f4` |
| text-secondary | `#5b5b63` | `#a0a0a8` |
| text-tertiary | `#9d9da6` | `#74747c` |

### 语义反馈色（仅功能性使用，不做装饰）
- Success: `#0e9f6e` / dark `#3ab586`
- Warning: `#d97706` / dark `#e0994f`
- Danger: `#dc2626` / dark `#e5564e`
- Info: 石墨 `#6e6e77` / `#8b8b93`

> 所有颜色必须走 `--app-*` CSS 变量；Element 变量在 `style.css` 中对齐
> （注意保持 main.ts 中 element 样式先于 style.css 引入）。Element 的
> `light-N` 在暗色下必须向底色混合，显式覆盖，防止浅色值漏进暗色。

## 3. 排版

- 字体：系统栈（macOS SF Pro / Windows Segoe UI / PingFang SC），
  提供真实字重；不再单独注册 Inter（此前单字重 + font-synthesis:none
  会导致标题无法加粗）
- 等宽：`--app-font-mono`，用于时钟、代码、哈希值等"仪器读数"，
  一律 `font-variant-numeric: tabular-nums`
- 层级：页面题 18px/600；区块题 14px/600；正文 14px/400；辅助 12px；
  大标题 letter-spacing -0.01em

## 4. 代码高亮：灰阶四步

用灰度深浅区分 token，不用色相：
- Light: key `#1a1a1e` / bool `#3d3d44` / string `#52525a` / number `#8a8a92`
- Dark: key `#f2f2f4` / bool `#c9c9cd` / string `#a0a0a8` / number `#6d6d75`

## 5. 圆角 / 阴影 / 动效

- 圆角收紧一档：卡片面板 12px，按钮输入 6-8px，小元素 4px
- 阴影仅用于浮层（弹窗、下拉）；平面层次一律用 1px 边框 + 发丝线
- 动效只有颜色/透明度/箭头 4px 位移过渡，160-220ms；
  禁用 scale / rotate / 卡片位移悬浮等炫技交互
- 尊重 `prefers-reduced-motion`

## 6. 布局

- Header 52px：品牌为石墨芯片（24px，7px 圆角）内嵌 16px 叶轮标 + 14px 名称；
  右侧幽灵图标按钮（36px，无边框）
- Sidebar 184px：item 8px 圆角；hover 表面加深；active = 灰阶浅底 +
  墨色文字 + 左侧 2px 内嵌墨色标线
- 主内容一张 card（12px 圆角），页内不再嵌套卡片容器，
  分区用发丝线（ToolPage 标题区、首页 hero）
- 首页 = 仪器面板：hero（眉题 + 题名 + 等宽时钟）→ 发丝线 →
  内联读数行（数值 22px/600 + 12px 标签，竖发丝线分隔）→ 工具网格
- 工具卡：250px 起自适应网格（默认窗口 3×3）；石墨图标芯片 34px，
  hover 时芯片变灰阶浅底，箭头 4px 滑入；无卡片位移

## 7. 品牌标与应用图标

- 标志：涡轮叶轮（Turbo 的本义）——7 片主叶 + 7 片分流短叶，轮毂带轴孔。
  与界面同一套灰度：墨底 `#1a1a1e`（浅色主色）+ 近白叶轮 `#ececee`（暗色主色），
  无渐变、无投影；底板外缘一圈发丝描边 `#303034`，用于在暗色 Dock 上界定边缘
- 源文件 `build/logo.svg`，底板按 macOS 图标网格（824/1024，圆角 185.4）；
  渲染为 `build/appicon.png` 后由 `wails3 task common:generate:icons` 派生 icns / ico
- 小尺寸（顶栏品牌标，≤ 24px）用简化版：去掉分流短叶的 7 叶叶轮（`BrandMark.vue`）

## 8. 禁止

- 不要引入任何色相做装饰（蓝/紫/绿/琥珀图标芯片一律禁止）
- 不要用阴影表达卡片层次
- 不要 hardcode 颜色（HTTP 方法约定色、语义反馈色除外）
- 不要 transform 类 hover 动效
- 不要在 scoped style 里写全局 html.dark 覆盖，用 CSS 变量
