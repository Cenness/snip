# UUI Loveship restyle inventory

## Source and token corrections

Tokens were checked against the current `develop` branch of
[epam/UUI](https://github.com/epam/UUI), specifically
[`_theme_loveship_light.scss`](https://github.com/epam/UUI/blob/develop/epam-assets/theme/variables/tokens/_theme_loveship_light.scss)
and
[`_theme_loveship_dark.scss`](https://github.com/epam/UUI/blob/develop/epam-assets/theme/variables/tokens/_theme_loveship_dark.scss).
The light theme entry point is
[`theme_loveship.scss`](https://github.com/epam/UUI/blob/develop/epam-assets/theme/theme_loveship.scss#L1-L8).
Component tokens are declared in
[`variables/loveship.scss`](https://github.com/epam/UUI/blob/develop/epam-assets/theme/variables/loveship.scss#L5-L27),
the grid in
[`variables/6px_grid.scss`](https://github.com/epam/UUI/blob/develop/epam-assets/theme/variables/6px_grid.scss#L1-L75),
and the Loveship IconButton color default in
[`IconButton.tsx`](https://github.com/epam/UUI/blob/develop/loveship/components/buttons/IconButton.tsx#L15-L24).

snip is an independent implementation, not affiliated with or endorsed by
EPAM. EPAM, UUI, and Loveship are named only to identify the design reference;
this repository does not include UUI source code or EPAM logos.

The supplied brief's neutral labels are shifted: in the upstream light theme,
`neutral-10` is `#F5F6FA`, `neutral-20` is `#EBEDF5`, and `neutral-30` is
`#E1E3EB`. Consequently `--uui-app-bg` is `#F5F6FA`, not `#E1E3EB`.
`#E1E3EB` is the light `neutral-30`/`--uui-divider-light`; the source wins.
Likewise, the actual Loveship `--uui-primary-50` is `#009ECC` (sky-50), not
`#008ACE`; `#008ACE` is the dark-theme sky-50. `--uui-critical-60` is
`#E22A2A` in light and `#E56248` in dark.

### Color mapping

| Existing UI role and location | Existing value | Theme token / resulting value |
| --- | --- | --- |
| Toolbar panel (`toolbar.go`) | `#F21B1E26` | `SurfaceMain`, `#FFFFFF` |
| Toolbar, palette, and swatch outlines | `#424956`, `#090B0F`, `#4B515B`, `#BCC4D0`, `#D8DCE3` | `ControlBorder` / `Neutral40`, `#CED0DB` |
| Toolbar separators (`toolbar.go`) | `#3A404B` | `DividerLight` / `Neutral30`, `#E1E3EB` |
| Toolbar active glyph and button label | `#FFFFFF` | `IconActive` / `TextOnPrimary`, `#303240` / `#FFFFFF` as appropriate |
| Toolbar tool hover and menu hover | `#303641` | `ControlHoverFill` / `Neutral10`, `#F5F6FA` |
| Toolbar selected-tool fill and outline | `#244D78`, `#438EE0` | `Primary10` / `#E1F4FA` and `Primary50` / `#009ECC` |
| Toolbar slider track, fill, thumb, outline | `#454C58`, `#5AA2F2`, `#E6EAF0`, `#448FE0` | `Neutral20` / `#EBEDF5`, `Primary50` / `#009ECC`, `SurfaceMain` / `#FFFFFF`, `Primary50` / `#009ECC` |
| Toolbar Save fill / hover | `#303641`, `#414957` | `SurfaceMain` / `#FFFFFF`, hover `Neutral10` / `#F5F6FA`; control outline `ControlBorder` / `#CED0DB` |
| Toolbar Upload fill / hover | `#1769B0`, `#287FC8` | `Primary50` / `#009ECC`, `Primary60` / `#0086AD` |
| Toolbar and palette drop shadows | `#38000000`, `#50000000` | UUI shadow level 2, rgba(29,30,38,.05) + rgba(29,30,38,.1) layers |
| Palette panel and empty-cell fill | `#22262E`, `#080A0D` | `SurfaceMain` / `#FFFFFF` |
| Palette hovered-cell fill / outline | `#353B46`, `#8CA6C8` | `Neutral10` / `#F5F6FA`, `ControlBorderHover` / `#6C6F80` |
| Native right-click menu (currently OS-drawn, no app color literals) | Windows system menu | Rasterized dropdown using `SurfaceMain`, `ControlBorder`, `Neutral10` hover, `TextPrimary`, and `TextTertiary` |
| Selected annotation swatch outline and color-wheel wedges (`toolbar.go`) | White and the listed palette colors | Annotation/user colors, intentionally not theme tokens |
| Selection frame (`overlay.go`) | Black outside + white inside | `Primary50` / `#009ECC` |
| Selected annotation's contrast dashes (`overlay.go`) | Black + white | `SelectionContrastDark` / `#1D1E26` and `SelectionContrastLight` / `#FFFFFF`; these remain content-independent contrast markers |
| Selection-handle fill/outline/shadow (`overlay.go`) | Not currently drawn | `SurfaceMain` / `#FFFFFF`, `Icon` / `#6C6F80`, shadow level 1 |
| Size tooltip background and text (`overlay.go`) | `#C0202020`, white | `TextPrimary` / `#303240` background, `Neutral0` / `#FFFFFF` text |
| Text-edit child control (`editor_windows.go`) | Annotation-colored/transparent | `SurfaceMain` / `#FFFFFF`, `ControlBorderFocus` / `#009ECC`, shadow level 1 |
| Tray icon rounded-square fill (`app_windows.go`) | `#2D89EF` | `Primary50` / `#009ECC` |
| Tray icon viewfinder glyph (`app_windows.go`) | White | `Neutral0` / `#FFFFFF` |
| Annotation colors, callout user colors, screenshot pixels, dimming, and image data | Various | Content, not chrome; retained unchanged |

The token aliases and source lines are:

| Token | Light value | Dark value | UUI source |
| --- | --- | --- | --- |
| Neutral palette, `neutral-0..100` | white, `#FAFAFC`, `#F5F6FA`, `#EBEDF5`, `#E1E3EB`, `#CED0DB`, `#ACAFBF`, `#6C6F80`, `#474A59`, `#303240`, `#000000` | white, `#FAFAFC`, `#E1E3EB`, `#ACAFBF`, `#6C6F80`, `#585B69`, `#474A59`, `#383B4A`, `#303240`, `#272833`, `#000000` | light L202-L213; dark L202-L213 |
| App/surface/divider | `#F5F6FA`, `#E1E3EB`, `#EBEDF5`, white | `#1D1E26`, `#303240`, `#383B4A`, `#272833` | light L219-L226; dark L219-L226 |
| Controls and icons | hover `#6C6F80`; border `#CED0DB`; focus `#009ECC`; icon `#6C6F80`; active `#303240`; disabled `#ACAFBF` | hover `#383B4A`; border `#585B69`; focus `#48A4D0`; icon `#E1E3EB`; active `#FAFAFC`; disabled `#ACAFBF` | light L228-L247; dark L228-L247 |
| Text | primary `#303240`; secondary `#474A59`; tertiary `#6C6F80`; disabled `#ACAFBF` | primary `#FAFAFC`; secondary `#E1E3EB`; tertiary `#ACAFBF`; disabled `#474A59` | light L259-L268; dark L259-L268 |
| Primary and critical semantics | primary-10 `#E1F4FA`, primary-50 `#009ECC`, primary-60 `#0086AD`, critical-60 `#E22A2A` | primary-10 `#334052`, primary-50 `#008ACE`, primary-60 `#48A4D0`, critical-60 `#E56248` | light L32-L36, L90-L96, L135-L142, L162-L169; dark L32-L36, L90-L96, L135-L142, L162-L169 |

The exact Loveship component radius, component sizes, and spacing are the
Loveship 6px-grid values: 3px control/dropdown radius and shadow levels in
`variables/loveship.scss` L18-L27; 30px and 36px sizes, 14px text, and 6px
padding/gaps in `variables/6px_grid.scss` L39-L75; and 6px grid unit in
L3. The requested toolbar uses a 24px icon inside its 36px button (larger
than the grid's default 18px icon at size 36); this intentional choice follows
the restyle brief. The specified 18px heading size and spacing increments are
also from the brief. The toolbar and popup retain existing interaction geometry
where changing it is unnecessary. Loveship's current `--uui-control-bg-hover`
aliases neutral-60 (dark gray in light mode, `_theme_loveship_light.scss`
L228-L241); the requested IconButton/menu hover is explicitly neutral-10, so
the restyle uses that lighter state instead of the generic control alias.

### Size mapping

| Existing geometry (`toolbar.go`, unless noted) | New UUI mapping |
| --- | --- |
| Toolbar height 40px; 7px outer padding | Panel height derived from 6px inset + 36px IconButton; 6px panel inset |
| 18px color button / annotation-color circle | 18px swatch circle; 1px `ControlBorder` |
| Slider width 88px, 2px track, 5px thumb radius | Keep the 88px interaction span; 2px track and 5px thumb follow existing scale |
| Tool button 30px, 16px icon grid, 3px gaps | 36px IconButton, 24px icon, 6px spacing |
| Save/Upload 20px high, 20px horizontal label padding | 30px Button, 14px body text, 12px horizontal padding |
| Toolbar separators inset 10px | 1px divider, vertically centered in the new toolbar panel |
| Palette cells 41×25px, 5px gaps, 6px padding | 24px swatches, 6px gaps, 6px padding; 3px dropdown radius |
| Selection resize handles: hit target 6px (`editor_windows.go`) | 8px visible square handle; retain at least the existing hit slack |
| Tooltip padding 4px; 3px radius; 6px offset (`overlay.go`) | 6px vertical / 12px horizontal; 3px radius |
| Editor font sizes 12px UI / 18px annotations (`editor_windows.go`) | 14px UI body / 18px headings and configured annotation font; Segoe UI |

Segoe UI is retained rather than bundling Source Sans Pro: it is available on
the supported Windows 10/11 systems, preserves the single-binary deployment,
and uses the existing native GDI font metrics without font installation or
runtime fallback work.

## Implementation plan

1. Add a pure-Go `Theme` token set for light and dark Loveship, DPI scaling, and
   color/font accessors; add `theme: auto|light|dark` with default `auto`, and
   resolve `auto` from Windows `AppsUseLightTheme`. Keep Segoe UI; no font
   asset or dependency is added.
2. Restyle and cover the toolbar, color dropdown, selection/tooltip, editor
   surface/edit control, and tray glyph in separate reviewable commits.
3. Replace the native context menu appearance with a rasterized UUI dropdown
   while preserving its commands, shortcuts, and mouse/keyboard behavior.
4. Update render tests/previews for 100% and 150% scale, README screenshots,
   and a changelog entry. Run targeted tests plus `go test ./...` and `go vet`
   after each area commit.

The target appearance is implemented with the existing Go software rasterizer;
shadows are kept local to small chrome bounds so they do not add per-frame
large-area blur work. The current editor screenshot is the captured desktop
image itself, so a page-colored margin can only be shown around a cropped image;
it must not alter exported pixels or capture behavior.

## Review renders

The headless `TestRenderUUIReviewImages` renderer writes toolbar default, hover,
active, palette-open, context-menu, overlay-selection, and editor-with-
annotations images at both 100% and 150% scale:

| State | 100% | 150% |
| --- | --- | --- |
| Toolbar default | [`toolbar-default-100.png`](./images/uui/toolbar-default-100.png) | [`toolbar-default-150.png`](./images/uui/toolbar-default-150.png) |
| Toolbar hover | [`toolbar-hover-100.png`](./images/uui/toolbar-hover-100.png) | [`toolbar-hover-150.png`](./images/uui/toolbar-hover-150.png) |
| Toolbar active | [`toolbar-active-100.png`](./images/uui/toolbar-active-100.png) | [`toolbar-active-150.png`](./images/uui/toolbar-active-150.png) |
| Palette open | [`palette-open-100.png`](./images/uui/palette-open-100.png) | [`palette-open-150.png`](./images/uui/palette-open-150.png) |
| Context menu | [`context-menu-100.png`](./images/uui/context-menu-100.png) | [`context-menu-150.png`](./images/uui/context-menu-150.png) |
| Overlay selection | [`overlay-selection-100.png`](./images/uui/overlay-selection-100.png) | [`overlay-selection-150.png`](./images/uui/overlay-selection-150.png) |
| Editor with annotations | [`editor-annotations-100.png`](./images/uui/editor-annotations-100.png) | [`editor-annotations-150.png`](./images/uui/editor-annotations-150.png) |

The original editor and selection-size previews, retained as before images, are
[`before/editor-preview-100.png`](./images/uui/before/editor-preview-100.png)
and
[`before/selection-size-preview-100.png`](./images/uui/before/selection-size-preview-100.png).
