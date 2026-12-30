# locales — 应用内文案唯一源

App 内所有面向用户的界面文案、错误提示、状态标签与通知文字都在 `locales/catalog/*.yaml` 维护。`locales/{zh-Hans,ja,en}.json` 与 `locales/catalog_gen.go` 都是生成产物，不要直接手改。

## 目录约定（新增功能无需改脚本）

- `_meta.yaml`：声明源语言（`source`）、语言列表（`locales`）、优先顺序（`priority_files`）与禁用术语（`forbidden_terms`）。
- `<feature>.yaml`：按功能拆分的词条文件（如 `common.yaml`、`chrome.yaml`、`calendar.yaml`、`sources.yaml`、`runtime.yaml`）。生成器会自动读取本目录下所有**不以 `_` 开头**的 `.yaml` 文件；新增功能只需新建一个 `<feature>.yaml` 即可。
- 跨 2 个及以上页面复用的词条统一放入 `common.yaml`，页面文件只放该功能独有的表达。

## 词条格式

```yaml
# 可直接写中文注释记录口径约定
example_count:
  note: 可选，会写入源语言 JSON 的 @key.description
  args:
    n: int # 支持 String 或 int
  zh-Hans: "{n, plural, other {# 项}}"
  ja: "{n, plural, other {# 件}}"
  en: "{n, plural, one {# item} other {# items}}"
```

可选保留字段：
- `allow_dup: true`：仅在确认两条词条三语完全一致但语义上需分开维护时使用。
- `allow_empty: true`：仅在某语言语法上确实不需要该片段时使用（如英文的 `deadline_in_prefix`）。

## 日常流程

```bash
go generate ./locales      # 合并 catalog/*.yaml → *.json → catalog_gen.go
go tool mygo i18n check    # 校验 ICU 格式与三语参数一致性
go test ./locales          # 校验源/产物同步、重复值、禁用术语、孤儿 key 与 AST 硬编码
```

确实不属于界面文案的字面量（如持久化兼容值、纯符号或协议缩写），可在同行添加 `// i18n:ignore` 豁免。
