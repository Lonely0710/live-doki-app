# LiveDoki interface artwork

- [Kubai Icons](https://github.com/kubai087/kubai-icons) MyGo (`github.com/kubai087/kubai-icons/packages/mygo` v0.36.0) is imported directly and provides outline and filled icons with native hover animations. See the [package license](../../resources/licenses/Kubai-MyGo.txt), [icon license](../../resources/licenses/Kubai.txt) and [third-party notices](../../resources/licenses/Kubai-third-party.txt).
- [Jelly Icons](https://madeofjelly.com) 0.3.0 supplies 39 desktop icon roles, including the sidebar navigation icons. Because Jelly ships only as a React npm package (`madeofjelly`), `scripts/render-jelly.cjs` exports each role offline into `currentColor` vector SVGs (`jelly/*.svg`) plus 30 fps motion tracks (`jelly.json.gz`). See the [MIT license](../../resources/licenses/Jelly.txt).
- The three themed animated default artist avatars (`A / 跟唱`, `B / 眨眼`, `C / 黑胶`) are layered pure-vector SVGs exported from Figma rack `11 / 艺人缺省头像 512 × 512` (`38:1599`). Each pose animates in the native painter (sway, mic/note float, sparkles, and continuous 360° vinyl spin) and respects Reduce Motion.
- The six empty scenes use transparent layers and sampled transforms. The app loads the artwork locally and respects Reduce Motion.

The app builds with the checked-in artwork. To regenerate the Jelly exports, make `playwright-core` available through Node's module search path or set `PLAYWRIGHT_PATH` to its module directory. Set `CHROME` to the Chromium executable if needed. Run from the repository root:

```sh
node scripts/render-jelly.cjs /path/to/madeofjelly/source
```

The same export writes the ten static feature icons to `assets/features/` and their website animations to `docs/features/`. Three of these roles are used only on the web and in the READMEs. They are excluded from the app.

The optional empty-scene exporter (`node scripts/render-scenes.cjs`) also needs the local Icon Studio artwork and `playwright-core` on Node's module search path.
