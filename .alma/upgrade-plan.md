# lobe-mygo：mygo v0.10.0 → v1.0.0-beta.13 升级路线

> 研究日期：2026-12-14。研究时未改 pkg/ catalog/ 源码、未 commit。
> go.mod / go.sum 已升级并保留（含新增 `tool` 指令，见 §5.0），备份在 `/tmp/go.mod.bak`、`/tmp/go.sum.bak`。
> mygo 参照仓库：`/tmp/mygo`（blob:none 浅克隆，tag v0.10.0 与 v1.0.0-beta.13）。

## 0. 结论先行

这不是普通的版本升级，而是 **引擎替换**：mygo 1.0 把 immediate-mode `ui` 换成 retained + signal 引擎
（官方文档 `docs/ui/migration.md`，区间内共 **2057 个提交**）。本仓库 195 个 `ui.*` 符号、约 340 个 Go 文件
（pkg 22.5k 行 + 测试 11k 行 + catalog/cmd/examples）全部受影响。官方提供迁移工具
`go tool mygo migrate-ui` 与静态检查 `go tool mygo vet`，应作为主干工具链。

实证（dry-run）：**pkg 174 文件 / 1428 TODO，catalog 149 / 200，cmd 1 / 1，examples 16 / 120，共 340 文件、1749 条 TODO**。
机械改写可自动完成，剩余为语义决策（状态入信号、控制流转 `ui.Show/For/Dynamic`、轮询改回调）。

## 1. 破坏性变更清单（对本仓库相关的部分）

### 1.1 引擎模型（影响所有文件）
| 旧 | 新 |
|---|---|
| `func(c *ui.Context)` 每帧重跑 | 视图 `func()` 只跑一次；窗口服务用 `c := ui.Current()` |
| `ui.Column(c)`、`ui.Button(c, …)` | `ui.Column()`、`ui.Button(…)`（隐式父栈） |
| 指针绑定 + 轮询（`Clicked()`、`Hovered()`、`Submitted()`、`Changed()`、`Dragged()`、`PointerPosition()`…） | 回调 `.OnClick/.OnHover/.OnSubmit/.OnPointer/.OnPointerMove` + 样式状态 `s.Hover(…)` 等 |
| `if`/`for`/`switch` 建元素 | `ui.Show`、`ui.For`、`ui.Dynamic` |
| `ui.Local(el, key, init)`、`ui.Handle` | `ui.NewSignal` + `ui.Effect`/`ui.OnCleanup`、`el.Ref(&el)` |
| `c.Key(k)` | `.Key(k)`（元素方法） |
| `c.Services()` 剪贴板 | `c.Clipboard().Text()/SetData(…)` |
| `c.After(d)` 轮询时间 | `c.After(d, fn)` 回调式 |
| `win.Invalidate()` | 信号 + `c.Post`（Invalidate 只重绘，migrate-ui 留 TODO） |

### 1.2 包移动 / 改名
- **颜色与对齐等值迁入新包 `style`**：`ui.Color/RGB/RGBA/Hex/Transparent/LinearGradient/GradientStop/ConicGradient`、
  `ui.Center/Start/End/Stretch/SpaceBetween`、`ui.Cursor*`、`ui.BorderDashed`、`ui.CubicBezier/EaseOut/…` 等 → `s.` 前缀。
- **主题色** `t.Surface`、`c.Theme().Accent` → `s.Palette.*`（注意：`s.Palette.X.Mix/Over` 按黑色混合，需先 `Resolve`）。
- `ui.ElementTransition` → `ui.Animate(&ui.Transition{…})` + `s.Enter/s.Exit`；`ui.Motion` → transform 属性
  （`s.X/s.Y/s.Scale/s.Pose`）。**默认动画属性集变窄**（不再含 position/size），migrate-ui 会补 `Position/Size/Colors/Shadow: true` 与 200ms 默认。
- `ui.Scroll` → `ui.ScrollView`；`ui.ScrollHorizontal/Both` → `ScrollView` + `s.Direction/s.Overflow`。
- `ui.Grid/GridState/Fr` → `ui.Box` + `s.Columns(s.Tracks(…))`（本仓库 pkg/layout/grid.go、examples 用到）。
- `ui.Progress` → `ui.ProgressBar`；`ui.ToastBase` → `ui.ToastViewportBase`（Toast.Data/Left() 没了）。
- 轮询 gone：`el.Hovered()` 等；`el.DoubleClicked()` → `.OnPointer`；`el.RightClicked()` → `.ContextMenu`。
- 同义异义：`ui.Effect`→`ui.ElementEffect`、`ui.Current`→`ui.AccessCurrent`、`ui.Placement`→`ui.TweenPlacement`、
  `ui.Transition*`→`ui.Page*`、`ui.Transform`→`ui.Matrix`、`ui.Selector`→`*ui.Set`/`ui.Selector[K]`。
- headless 基类全改：`TabsBase/SegmentedBase` 去掉计数、`Tab()/Segment()` 去索引；`MenuParts.CheckItem(*Signal[bool])`、
  `Submenu()` 返回自带 `*MenuParts`；`Popover/Dialog/AlertDialog` 返回 void、按信号显隐；`AlertDialog` 按钮改 `ui.AlertButton`。
- 控件签名：`ui.Switch(on, label)`、`ui.SliderBase(v, lo, hi, SliderOptions{…})`、`ui.Image(func() ImageSource)`、
  `el.Draggable(*Signal[Point], …)`、`ui.FindBar(open, query, fn, current)`、`el.Ref(&el)`（旧 `ui.Ref` 没了）。
- 文本输入方法归型：`Placeholder/OnSubmit/MaxLength/…` 在 `*ui.TextInputElement` 上，须先于 `.Style(…)` 调用。
- `ui.KeyboardType/ReturnKeyType/Capitalization` → `ui.KeyboardKind/ReturnKeyKind/CapitalizeKind`；`ui.Align/Cursor/BorderStyle/Pose` → `style.Alignment/CursorShape/LineStyle/Transform`。
- 静默变更（编译不报错但行为变）：零值 `ui.Matrix` 塌缩平面；`style.Color{…}` 字面量被样式属性忽略（须 `s.RGB/s.Hex`）；
  `el.Focus()` 只给一次（视图内用 `el.AutoFocus()`）；`Tab()/Segment()` 按调用顺序编号；`ui.DecodeBitmap` 不再收 WebP/BMP；
  `c.Theme()` 等在视图体只读一次（像信号一样读）。

### 1.3 子包
- **ui/markdown**：`View/Stream` 返回 `*ViewElement`，`Stream(src, done, opts)` 贯穿整个回复生命周期（不再切换 View）；
  `Revealed(el)` → `el.Revealed()` reader；`CodeBlock`/`Code` 每块跑一次，`b.Code()`/`b.Open()` 在绑定里读；
  `Theme.CodeColors` 变 `*markdown.CodeColors`（不再是 `*editor.Theme`）；无 `OnLink` 时路径链接不再走 Router。
  → 直接命中 `pkg/markdown/markdown.go`（用了 `mmd.Stream/View/Revealed/Reveal/CodeBlock` 回调与 `ui.Local` 缓存 opts）。
- **ui/editor**：retained，改字段后须 `st.Refresh()`；语言进新包 `ui/syntax`（`editor.Language/TokenKind` 等为别名，可编译）；
  `Language.Highlighter` → `Tokenizer: editor.HighlighterFunc(…)`；编辑器自带 `editor.Font/InputEvent`。
  → 命中 `pkg/code/theme.go`、`pkg/code/highlighter.go`。
- **plugins/glass**：新增 `glass.Blur{Radius, Mask}`（纯 backdrop blur）、`glass.ScrollEdge`、`el.Material/MaterialFunc`、
  `el.NativeGlass(spec)`；`ui.NativeGlassMaterial/MaterialBuilder` 改名。→ 解锁 glass TODO（见 §4）。
- Dialog：`Dialog.Save` 在 web 后端仍 `errUnsupported`（internal/web/web.go:362）→ 保存对话框 TODO 不解锁。

## 2. 编译错误实证（升级后 `go build ./...`）

go.mod 升级后首批报错（依赖包失败会截断下游，实际面远大于此）：

```
pkg/theme/tokens_gen.go:9-18: undefined: ui.Color        （×10+，颜色已迁 style 包）
pkg/motion/transition.go:18-109: undefined: ui.ElementTransition / ui.Motion （×12+）
```

migrate-ui dry-run 汇总（比编译错误完整）：

| 目录 | 待迁文件 | TODO |
|---|---|---|
| pkg | 174 | 1428 |
| catalog | 149 | 200 |
| cmd | 1 | 1 |
| examples | 16 | 120 |

TODO 大头（聚合后）：样式链改属性（.TextColor/.Background/.Radius/.Shadow/.InsetShadow/.Cursor/… ≈数百条）、
`c.Key` gone（47）、`Hovered()` gone（23）、`ui.Local` gone（16）、`if/for` 只跑一次须 `Show/For/Dynamic`（27+）、
轮询回调化（Clicked/Submitted/Chosen…）、`ui.Local` 缓存的 handler 写指针须入信号、`style.Color{}` 字面量（3，pkg/theme）、
动画/transform 属性化、`panelRow/agentAvatar` 等自带组件去 context 参数。明细已存 `/tmp/migrate-todos.txt`。

## 3. 受影响文件清单（按冲击度）

- **全量重写级**：`pkg/motion/transition.go`（ElementTransition→Transition/Animate，4 个导出函数签名全变）、
  `pkg/theme/*`（tokens_gen.go 的 ui.Color、theme.go 的 style.Color 字面量、shadow.go）、`pkg/internal/testkit`（NewTester 164 处）。
- **组件级重写**（轮询→回调、Local→信号、样式链→属性）：pkg/action、choice、code、display、feedback、field、form、
  layout、nav、overlay 下几乎全部组件（约 60 个组件文件 + 同名测试）。
- **子包适配**：`pkg/markdown/markdown.go`（Stream 生命周期 + Revealed reader + CodeBlock 回调）、
  `pkg/code/theme.go`、`pkg/code/highlighter.go`（editor Refresh/Tokenizer）。
- **展示层**：catalog 全部 register/basic/variants（149 文件，多数机械）、cmd/gen-shots、examples/desktop、examples/gallery。
- **轻**：pkg/lucide（仅 *ui.SVG，基本不动）、pkg/internal/l10n（不碰 ui）。

## 4. TODO.md「Blocked on mygo」解锁判定

| 项 | 判定 | 依据 |
|---|---|---|
| Backdrop blur（glass：Block、ActionIcon(Group)、Alert、Segmented、viewer toolbar、Layout 页脚） | ✅ **解锁** | `plugins/glass` 新增 `glass.Blur{Radius, Mask}`（渐进 mask）与 `glass.ScrollEdge`；元素级 `el.Material/MaterialFunc` 可随信号重涂 |
| Drop shadow（viewer 控制 halo 的 filter: drop-shadow） | ❌ 仍阻塞 | style 包只有 `s.Shadow(BoxShadow…)`，无 drop-shadow/path mask |
| Web 保存对话框（Image 下载） | ❌ 仍阻塞 | internal/web 的 ShowSaveDialog 仍回调 errUnsupported |
| ColorPicker 吸色器 | ❌ 仍阻塞 | 全树无 eyedropper/screen-sampling API |

另：Markdown 的 Mermaid 仍须 pele（go.mod 未引入），但 markdown 的 per-language `Code` 钩子让接入点更清晰；
`Image` 的剪贴板复制（P2）继续可用（`c.Clipboard()`）。

## 5. 分阶段任务清单

验收统一为：**`go build ./... && go test ./...` 通过**，阶段 2 起再加 **`go tool mygo vet .` 无 finding**。

### 阶段 1：依赖升级 + 机械迁移 + 修编译（1 个 PR）
- 1.0 `go get github.com/egoist/mygo@v1.0.0-beta.13`；`go mod edit -tool=github.com/egoist/mygo/cmd/mygo && go get tool`
  （go.mod 已含此 tool 指令，保留——migrate-ui/vet 是后续阶段的主力工具；不想要可 `go mod edit -droptool` 还原）。
- 1.1 `go tool mygo migrate-ui pkg` → 审 diff → `-write`；同法 catalog、cmd、examples（工具一次只收一个目录）。
- 1.2 手工清扫 migrate-ui 留下的 `// TODO(mygo 1.0)`：优先 pkg/motion、pkg/theme、pkg/internal/testkit，再逐组件。
- 1.3 修编译直至 `go build ./...` 绿；此阶段允许行为回退（如 hover 态暂缺），不允许跳过 TODO。
- 验收：build 绿；`grep -rn 'TODO(mygo 1.0)' pkg catalog cmd examples` 为空。

### 阶段 2：语义适配（按子系统分 4~6 个 PR）
- 2.1 **状态入信号**：组件内 `ui.Local`/指针改 `ui.NewSignal`；handler 写状态处（colorpanel、hotkeyinput、editable、
  datepicker、upload 等 16 处）改信号写；视图体读状态处改绑定/函数属性。
- 2.2 **控制流**：27 处 if/for/switch 建元素改 `ui.Show/For/Dynamic`；catalog 的循环演示改 `ui.For`。
- 2.3 **轮询改回调**：`Clicked/Hovered/Submitted/Chosen/Dragged/PointerPosition` → On* 回调与 `s.Hover/s.Pressed` 样式；
  组件对外 API（如 Button 的 stateOf）改为信号驱动。
- 2.4 **子包适配**：pkg/markdown（Stream 贯穿生命周期、Revealed reader、CodeBlock 绑定读）、pkg/code（editor.Refresh、
  Tokenizer 别名核验）、pkg/overlay（Popover/Dialog 返回 void + Placement）、pkg/feedback（Toast/Modal/AlertDialog 新形）。
- 2.5 **测试**：91 个 NewTester 文件按新 Tester 语义修（视图跑一次后驱动信号断言）；补 `mygo vet` 回归。
- 验收：每 PR build+test 绿；阶段尾 `go tool mygo vet .` 零 finding；examples/desktop、examples/gallery 手动过一遍。

### 阶段 3：解锁 TODO 项 + 新特性（独立 PR，逐个）
- 3.1 glass：Block/ActionIcon/Alert/Segmented/viewer toolbar/Layout 页脚接 `glass.Blur`（保留 60% 填充为降级路径，
  `c.Preferences().ReduceTransparency` 时回退）；文件：pkg/layout/block.go、pkg/action/actionicon.go、
  pkg/feedback/alert.go、pkg/action/segmented.go、pkg/display/imagechrome.go、pkg/layout/header.go、layout.go。
- 3.2 借新能力勾掉普通 TODO：Markdown per-language Code 钩子（表格宽度、details/summary）、`c.Clipboard()` 的
  Image 复制按钮、`el.AutoFocus`、`ui.GridView`（Select 虚拟化 listHeight）。
- 验收：对应组件测试补 glass/降级两态断言；TODO.md 勾项并更新 “Blocked on mygo” 一节（仅剩 drop-shadow、web 保存、吸色器）。

## 6. 风险点

1. **静默行为变更最危险**：`style.Color{}` 字面量、零值 Matrix、Focus 一次、Tab/Segment 顺序、DecodeBitmap 格式、
   视图体读窗口值只一次——编译过了≠对了，靠 `mygo vet` + Tester 断言 + examples 手测三层兜底。
2. **组件 API 是公开面**：本仓库组件签名带 `c *ui.Context`，1.0 后应去掉；对下游是破坏性变更，建议一次 bump 到
   v1 alpha 并在 CHANGELOG 标注（仓库根有 CHANGELOG.md）。
3. **测试重写量大**（11k 行、91 文件用 Tester）：轮询断言全部改为信号驱动断言，阶段 2 的工作量主体。
4. **markdown Stream 生命周期语义变**：`Animated` 切换 View/Stream 的现有用法必须改为单一 Stream + done 信号，
   pkg/markdown 的对外契约（Revealed(el)）随之变。
5. **web/移动端目标**：examples 有 web 构建；glass 在 web 的表现、Dialog/剪贴板 web 行为需按平台分别验收。
6. **工具单次单目录**：migrate-ui 一次只接受一个目录，且对 dot-import 文件跳过——迁移后 grep 确认无漏网。
7. **性能回归**：retained 引擎下每帧重建的写法失效；DraggablePanel/SortedList/ImageViewer 这类高频交互组件需实测。