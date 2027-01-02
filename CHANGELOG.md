# Changelog

## Unreleased

- Restyled the native editor chrome using visual tokens from EPAM UUI's
  Loveship themes, including the toolbar, color palette, context menu, selection
  handles, and size tooltip. Added the `theme` setting (`auto`, `light`, or
  `dark`); existing configuration files gain the setting with the `auto`
  default. snip is independent and is not affiliated with or endorsed by EPAM.
- Removed the toolbar's separate drag handle and manual repositioning; the
  toolbar remains automatically positioned beside the selection.
- Streamed Explorer file uploads directly from disk instead of loading the
  entire selected file into memory.
- Added `--version` to print the app version; release builds report their
  release tag.
