# Gately 管理界面改造规范

本次改造是在现有 Element Plus 视觉与 15 个色系换肤体系上的精修：统一令牌、理清信息层次、提升交互反馈与移动端体验。现有配色、换肤入口（调色盘、亮暗、强调色、圆角偏好）、品牌元素全部保留，2026-11 的整体重画方案已被否决，不再尝试。

## 1. 设计令牌

全部定义在 `web/src/style.css` 的 `:root`，组件样式引用令牌，禁止新增写死的字号、间距、圆角像素值。

| 类别 | 令牌 | 用途 |
| --- | --- | --- |
| 间距 | `--g-space-0`…`--g-space-8`（2/4/6/8/10/12/16/20/24px） | gap、padding、margin |
| 字阶 | `--g-fs-xs/sm/md/base/lg/xl/2xl`（11/12/13/14/16/20/26px） | 角标、说明、次级正文、正文、小标题、页标题、指标数字 |
| 行高 | `--g-lh-tight` / `--g-lh-base` | 标题 / 正文 |
| 圆角 | `--g-radius`（卡片，随色系变化）、`--g-radius-sm`、`--g-radius-xs`、`--g-radius-pill` | 卡片 / 控件块 / 小标签 / 胶囊 |
| 阴影 | `--g-shadow-sm/md/lg` | 悬浮卡片、弹出层；按文字色混合，暗色自动变淡 |
| 交互 | `--g-hover-bg`、`--g-focus-ring` | 行悬停底色、键盘焦点环 |
| 动效 | `--g-ease`、`--g-dur-fast`(120ms)、`--g-dur`(200ms) | 过渡；系统「减少动态效果」时自动归零 |
| 滚动条 | `--g-scrollbar-thumb/-hover/-active`、`--g-scrollbar-size` | 滑块颜色，随皮肤变化，写死深色底的区域就地覆盖；实测占位宽度（触屏为 0），用于抵消布局位移 |
| 颜色 | `--el-color-*`、`--g-text-primary/success/warning/danger`、`--g-border`、`--g-chart-2` | 由 `themes.ts` 按色系生成，不写死十六进制颜色 |

约束：`web/scripts/check-style-tokens.mjs` 统计每个 `.vue` 中写死的像素值，只许减少（`tests/styleTokens.test.mjs`、`pnpm build` 都会校验）。改造某个文件把数字降下来后运行 `node scripts/check-style-tokens.mjs --update` 更新基线；新组件必须为 0。宽高、定位、边框、`calc()` 内的值不受约束。

## 2. 组件复用目录（先找现成的，再考虑新建）

列表与卡片：`EntityCard`（列表项卡片，含 lead/title/sub/status/actions/meta 插槽）、`GroupedList` + `GroupHeader`（分组、排序、批量）、`ListTools`（搜索 + 排序按钮）、`ListModes`、`ListPager`、`CompactToggle`、`MoreActions`（手机上收起次要操作）、`StatusBadge`（统一状态徽标：ok/running/warn/error/pending/off/info）、`Field`（标签 + 值）、`ClampText`、`UrlLink`、`Sparkline`、`RingGauge`、`TrendChart`。

状态与反馈：`EmptyState`（新，统一空状态，代替 `el-empty`）、`ListSkeleton`（新，首屏骨架，代替列表首次加载的 `v-loading`）、`LoadError`（加载失败，`bar` 为轮询偶发失败）、`FreshnessBadge`、`ModuleBanner`、`ReadonlyBanner`。

页面与表单：`PageHeader`（页标题、描述、文档链接、操作区）、`EditFooter`（编辑弹窗底部，接 `useEditGuard`）、`SaveBar`（设置页吸底保存栏）、`AdvancedToggle`（常用字段在前，其余收起）、`SecretInput`、`DurationInput`、`ListInput`、`ProxyInput`、`GroupInput`、`IPAccessEditor`、`HeaderEditor`。

组合式函数：`useEditGuard`/`useLeaveGuard`（未保存保护）、`useImpactConfirm`（删除/停用影响确认）、`usePager`、`useGroupSort`、`usePolling`（页面隐藏时暂停）、`useIsMobile`、`useCompactView`、`useFormValidate`、`useClipboard`、`useCollapsed`。

新建公共组件的条件：同一模式在两个以上页面出现。新组件放 `web/src/components/`，写清用途注释，样式只用令牌。

## 3. 页面模式

**列表页**：`PageHeader`（标题 + 一个主操作「新建」）→ 可选的概要条（数量、异常数）→ `ListTools` → `GroupedList`/`EntityCard`。每行：状态用 `StatusBadge` 或状态点，主操作 1～2 个直接放在行内，其余进「更多」。首次加载用 `ListSkeleton`，空列表用 `EmptyState` 并附「新建」或模板引导，加载失败用 `LoadError`。

**编辑表单**：
- 字段按「必填与常用 → 行为选项 → 高级」分区，高级字段收进 `AdvancedToggle` 或折叠分区；字段超过约 12 个、或有多组相互独立的设置时，用分区标题或标签页分组，标签栏吸顶（全局样式已支持）。
- 弹窗底部统一用 `EditFooter`，保存按钮在右；长表单的标题与底部固定，只滚动内容区（全局样式已支持）。
- 校验错误就地显示在字段下方，提交失败时滚动到第一个错误字段。
- 依赖关系清楚：开关关闭时，下属字段收起，避免只置灰。
- 帮助说明用 `.form-help`，一行写清，长说明用 `ClampText`。

**设置页**：分卡片，底部 `SaveBar`；只修改变动的项。

**概览/仪表**：最上方是「需要处理的事」（异常、即将到期、失败），其次关键指标，再是趋势与最近事件。

## 4. 视觉细节

- 层次靠留白、字重与次要文字色区分，少用分割线与边框嵌套（卡片里不再套带边框的卡片，用 `--el-fill-color-light` 底色块代替）。
- 数字指标用 `--g-fs-2xl` + `font-variant-numeric: tabular-nums`，单位用次要色小字。
- 悬停：可点击的行或卡片用 `--g-hover-bg` 与 `--g-dur-fast` 过渡；卡片悬浮可用 `--g-shadow-sm`。
- 图标统一用 `lucide-vue-next`，按需单个导入，尺寸 14/16/20。
- 暗色、15 个色系、强调色、圆角偏好（sharp/round）下都要好看，`punk` 等特殊色系的专属样式不能被覆盖。

- 滚动条由 `style.css` 全局处理，组件里不写 `scrollbar-color` / `scrollbar-width: thin`：Chrome 会因此忽略自绘滚动条，退回浮在内容上的覆盖式。只有标签栏这类横向滑动条才用 `scrollbar-width: none` 隐藏。

## 5. 移动端（< 768px）

- 点击目标至少 40px（全局样式已处理按钮、输入框、下拉框、单选按钮组，组件里不要再写死更矮的高度），行内操作超过 2 个时用 `MoreActions`。
- 表格改卡片；工具栏折行后不吸顶（`.g-sticky-desktop`）。
- 弹窗在手机上全屏或接近全屏，表单标签在上（`label-position="top"`），底部按钮固定可见。
- 不出现横向滚动条；长地址、密钥换行或截断加复制。

## 6. 性能（第一优先）

- 不新增运行时依赖；重组件（图表、终端、拓扑、编辑器）用 `defineAsyncComponent` 或路由懒加载。
- 长列表只渲染当前页（`usePager`），轮询用 `usePolling`（页面隐藏时暂停），定时器在卸载时清理。
- 动效只用 `transform`/`opacity`；避免大面积 `backdrop-filter` 与持续动画（骨架屏除外，且有加载完即移除）。
- 计算属性代替模板里的重复计算；大对象用 `shallowRef`。
- 改造后对比该页面 chunk 体积（`pnpm build` 输出），不能明显增大。

## 7. 安全（第一优先）

- 不用 `v-html` 渲染用户或后端数据；富文本走 `<i18n-t>` 插槽或 `markdown.ts` 的安全渲染。
- 密钥字段用 `SecretInput`，不在列表、日志、URL 里出现明文。
- 只读账号：写操作入口隐藏或禁用（沿用现有 `readonly` 判断与 `tests/readonlyActions.test.mjs`）。
- 删除、停用等破坏性操作必须经过 `useImpactConfirm`，不绕过现有确认与回滚流程。
- 外链加 `rel="noopener noreferrer"`。

## 8. 多语言与无障碍

- 新文案按 `web/src/locales/README.md`：10 种语言全部补齐，`node scripts/check-i18n.mjs` 通过；产品与协议名保持原文。
- 图标按钮必须有 `aria-label` 或 `title`；状态不能只靠颜色表达（配文字或图标）；键盘可达，焦点可见。
- 对比度：主题配色由 `tests/themeContrast.test.mjs` 保证，组件不要自行降低文字对比度。

## 9. 验收

每个改造的页面都要：
1. `cd web && pnpm test && pnpm build` 通过（含 i18n、Element 登记、令牌棘轮、类型检查）。
2. 起真实实例，用 Playwright 在桌面 1440×900 与手机 390×844 逐页检查：加载、空状态、新建、编辑保存、删除确认、只读账号、暗色与至少两个其他色系，截图核对，无控制台错误、无横向滚动。
3. 门禁冒烟 `bash .claude/skills/gately-ops/smoke/run.sh <仓库目录>` 通过；改动了界面结构导致冒烟选择器失效时更新用例，不删用例。
4. 交互逻辑有可抽出的纯函数时放在 `.ts` 并补 `web/tests/*.test.mjs`。
