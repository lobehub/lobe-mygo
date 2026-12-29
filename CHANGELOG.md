# Changelog

## Unreleased

### Breaking changes

- Upgraded to MyGo `v1.0.0-beta.18`, which replaces the immediate-mode renderer with a retained, signal-driven UI engine. A view builds when it mounts, and reactive bindings update it as state changes.
- View and component signatures drop the explicit `*ui.Context` parameter. Use `ui.View(func() { … })`, call `theme.Apply()` at the top of the window view, and read tokens with `theme.TokensOf()`.
- Register callbacks such as `OnClick`, `OnChange`, `OnSubmit`, and `OnChoose` for user events. This replaces per-frame polling and event return values.
- Controlled components share a caller-owned `*ui.Signal[T]` for values such as input text, selection, open state, and item order. Use `ui.NewSignal` to initialize it, `Set` to update mounted controls, and `Get` inside reactive bindings. User interactions write to the same signal.
- `MarkdownProps.OnLink` is `func(url string) bool`: return true when the click is handled, false to defer to the built-in browser opening and anchor scrolling.

### Other changes

- Button with six variants and three sizes.
- Lobe UI tokens generated into Go.
- `theme.Config` applies an app's own light and dark tokens, and `PrimaryForeground` sets the label color on solid primary surfaces.
- `AlertProps.Selectable` lets people select and copy an alert's text.
- `HotkeyProps.Size` supports compact `theme.Small` key caps, used by small `SearchBar` inputs.
- Web catalog of live MyGo demos.
