package bulletin

import (
	"encoding/xml"
	"fmt"
	"html"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"livedoki/internal/domain"
	"livedoki/internal/normalize"
)

var (
	publicURL  = regexp.MustCompile(`https://[a-zA-Z0-9.-]+/[a-zA-Z0-9_./-]+(?:\?[^\s"'<>]*)?`)
	profileURL = regexp.MustCompile(`(?i)^https://(?:www\.)?(?:x|twitter)\.com/([a-z0-9_]{1,15})/?$`)
)

// Older configurations may only specify an artist homepage. A declared
// twitter:site or a unique profile is sufficient. Never infer an account
// from a display name, a third-party search result or a paid badge.
func (r reader) identify(a domain.Artist) (domain.Artist, error) {
	if len(a.XAccounts) > 0 || a.OfficialURL == "" {
		return a, nil
	}
	if u, err := url.Parse(a.OfficialURL); err != nil || u.Scheme != "https" || u.User != nil || u.Host == "" {
		return a, nil
	}
	p, err := r.page(a.OfficialURL)
	if err != nil {
		return a, err
	}
	if m := siteMeta.FindStringSubmatch(p.Text); m != nil {
		a.XAccounts = []string{m[1]}
		return a, nil
	}
	var found string
	for _, m := range anchorRE.FindAllStringSubmatch(p.Text, -1) {
		if h := profileURL.FindStringSubmatch(m[1]); h != nil {
			switch strings.ToLower(h[1]) {
			case "share", "intent", "search", "home", "i", "login", "explore":
				continue
			}
			if found != "" && !strings.EqualFold(found, h[1]) {
				return a, nil
			}
			found = h[1]
		}
	}
	if found != "" {
		a.XAccounts = []string{found}
	}
	return a, nil
}

// A recent hashtag feed is a fallback. Accept one official embed in the
// matching item and no ambiguous destinations. Do not retain the article.
func (r reader) feedLinks(p searchPlan, artist domain.Artist, result *domain.SocialLookup) error {
	tag := strings.Join(strings.Fields(artist.Name), "")
	feed := "https://note.com/hashtag/" + url.PathEscape(tag) + "/rss"
	page, err := r.page(feed)
	if err != nil {
		return err
	}
	var rss struct {
		Items []struct {
			Title       string `xml:"title"`
			Description string `xml:"description"`
		} `xml:"channel>item"`
	}
	if xml.Unmarshal(page.Body, &rss) != nil || len(rss.Items) == 0 {
		return fmt.Errorf("%s %w", feed, errNoMatch)
	}
	for _, item := range rss.Items {
		if !strings.Contains(normalize.Key(item.Title+" "+flat(item.Description)), normalize.Key(p.title)) {
			continue
		}
		var posts, targets []string
		for _, u := range publicURL.FindAllString(html.UnescapeString(item.Description), -1) {
			for _, h := range artist.XAccounts {
				if post := socialLink(u, h, "", false); post != "" && !slices.Contains(posts, post) {
					posts = append(posts, post)
				}
			}
			if target := officialDetail(u, artist.OfficialURL); target != "" && !slices.Contains(targets, target) {
				targets = append(targets, target)
			}
		}
		if len(posts) != 1 || len(targets) > 1 {
			continue
		}
		result.Post = posts[0]
		if len(targets) == 1 {
			result.Target = targets[0]
		}
		return nil
	}
	return nil
}

func (r reader) discover(p searchPlan, artist domain.Artist) (Result, error) {
	var out Result
	result, err := r.search(p, artist)
	if result.Post == "" && p.missing {
		if fallback := r.feedLinks(p, artist, &result); fallback != nil {
			out.Warnings = append(out.Warnings, fallback.Error())
		}
	}
	if err != nil && result.Post == "" {
		return out, err
	}
	if err != nil {
		out.Warnings = append(out.Warnings, err.Error())
	}
	if old := p.parent.Social; old != nil && old.Query == p.query && old.Post != "" && slices.ContainsFunc(artist.XAccounts, func(h string) bool { return socialLink(old.Post, h, "", false) != "" }) {
		if result.Post == "" || result.Post == old.Post && result.Target == "" {
			result.Post, result.PublishedAt = old.Post, old.PublishedAt
			result.Target = officialDetail(old.Target, artist.OfficialURL)
		}
	}
	out.Lookups = []Lookup{{p.parent, result}}
	// The primary announcement may itself link a feature outside its dated rows.
	if result.Target == "" {
		for _, raw := range publicURL.FindAllString(p.parent.RawText, -1) {
			if u := officialDetail(raw, artist.OfficialURL); u != "" && normalize.URL(u) != normalize.URL(p.parent.URL) {
				if result.Target != "" && normalize.URL(result.Target) != normalize.URL(u) {
					return out, nil
				}
				result.Target = u
			}
		}
	}
	if err := r.corroborate(p, result, &out); err != nil {
		return out, err
	}
	return out, nil
}
