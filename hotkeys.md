# Keyboard Shortcuts

## Capture

- `Alt+1` starts a capture by default. Change the global shortcut with `hotkey`
  in `config.yaml`; supported modifiers are `Alt`, `Ctrl`, `Shift`, and `Win`.
- `Enter` or `Space` confirms the current capture.
- `Esc` cancels the current capture. If the color palette or context menu is
  open, `Esc` closes it first.

## Editor

These shortcuts apply when the text editor is not active:

| Shortcut | Action |
| --- | --- |
| `Ctrl+Z` | Undo |
| `Ctrl+Y` or `Ctrl+Shift+Z` | Redo |
| `Ctrl+C` | Copy image |
| `Ctrl+S` | Save image |
| `Delete` or `Backspace` | Delete the selected annotation |
| Mouse wheel | Adjust tool size in 0.25 increments |

## Context Menu

Right-click to open the menu. Use `Up` and `Down` to move between enabled
items, `Enter` or `Space` to choose one, and `Esc` to close the menu. The menu
also shows the available shortcuts for its actions.

## Drawing Modifiers

Hold these keys while drawing:

- `Shift` snaps arrows and lines to straight angles, constrains rectangles,
  ellipses, pixelate regions, and dim areas to squares, or makes a pen stroke a
  straight segment from its start to its endpoint.
- `Ctrl` fills rectangles and ellipses.
- `Alt` dims the surroundings for rectangles and ellipses. Use the `Dim Area`
  tool to keep a rectangular region clear and dim the surroundings.

## Text Editing

- `Enter` commits the text edit.
- `Shift+Enter` inserts a newline.
- `Esc` commits the text edit; it does not cancel the capture while text editing
  is active.