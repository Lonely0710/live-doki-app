package updater

import (
	"testing"
)

func TestParseMarkdownAndSafeURL(t *testing.T) {
	src := `## 2.0.1

新增 **Liquid Glass** 更新弹窗与 *顺滑* 动效。

- 支持 ` + "`updater.json`" + ` 自动检查
- 查看 [更新日志](https://github.com/Lonely0710/live-doki-app/releases)
- 忽略 [危险链接](javascript:alert(1))
- <b>raw html</b>

> 签名验证通过后才替换应用

` + "```sh\ngo test ./...\n```" + `

---
`
	blocks := ParseMarkdown(src)
	if len(blocks) != 6 {
		t.Fatalf("got %d blocks, want 6: %+v", len(blocks), blocks)
	}
	if blocks[0].Kind != BlockHeading || blocks[0].Level != 2 {
		t.Fatalf("block 0 = %+v, want H2", blocks[0])
	}
	if blocks[2].Kind != BlockList || len(blocks[2].Items) != 4 {
		t.Fatalf("block 2 = %+v, want 4-item list", blocks[2])
	}
	// Verify javascript: link was downgraded to plain text without trailing ")".
	unsafeItem := blocks[2].Items[2][0]
	for _, in := range unsafeItem.Inlines {
		if in.Kind == InlineLink {
			t.Fatalf("unsafe link should be stripped, got %+v", in)
		}
		if in.Kind == InlineText && in.Text != "忽略 危险链接" {
			t.Fatalf("unexpected downgraded link text: %q", in.Text)
		}
	}
	// Verify https: link was preserved.
	safeItem := blocks[2].Items[1][0]
	foundLink := false
	for _, in := range safeItem.Inlines {
		if in.Kind == InlineLink && in.URL == "https://github.com/Lonely0710/live-doki-app/releases" {
			foundLink = true
		}
	}
	if !foundLink {
		t.Fatalf("expected https link in %+v", safeItem.Inlines)
	}
	if blocks[3].Kind != BlockQuote {
		t.Fatalf("block 3 = %+v, want quote", blocks[3])
	}
	if blocks[4].Kind != BlockCode || blocks[4].Text != "go test ./..." {
		t.Fatalf("block 4 = %+v, want code block", blocks[4])
	}
	if blocks[5].Kind != BlockRule {
		t.Fatalf("block 5 = %+v, want rule", blocks[5])
	}
	if !SafeURL("https://example.com") || !SafeURL("http://example.com") || !SafeURL("mailto:a@b.c") {
		t.Fatal("SafeURL rejected safe schemes")
	}
	if SafeURL("javascript:alert(1)") || SafeURL("file:///etc/passwd") {
		t.Fatal("SafeURL accepted unsafe scheme")
	}
}
