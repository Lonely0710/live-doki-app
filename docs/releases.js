// Both the Pages snapshot and the browser use GitHub's publication flags.
// Keep only the short excerpt used in the timeline, never assets or HTML.
function releaseExcerpt(body) {
  return String(body || '')
    .replace(/<!--[\s\S]*?-->/g, '')
    .split(/\r?\n/)
    .map(line => line.trim())
    .filter(line => line && !/^(?:#|!\[|---|https?:\/\/)/.test(line))
    .map(line => line.replace(/^(?:[-*+] |\d+\. )/, '')
      .replace(/!?\[([^\]]*)\]\([^)]*\)/g, '$1')
      .replace(/<[^>]*>|[*\x60]/g, '').trim())
    .find(Boolean) || '';
}

async function publishedReleases(request) {
  const entries = new Map();
  for (let page = 1; ; page++) {
    const rows = await request('releases?per_page=100&page=' + page);
    if (!Array.isArray(rows)) throw new Error('GitHub releases unavailable');
    for (const r of rows) {
      if (r?.draft !== false || r.prerelease !== false || !r.published_at ||
          !Number.isFinite(Date.parse(r.published_at)) || !r.tag_name) continue;
      const tag = r.tag_name;
      const name = (r.name || '').trim();
      const excerpt = Array.from(releaseExcerpt(r.body));
      entries.set(tag, {
        tag, date:r.published_at, title:name === tag ? '' : name,
        summary:excerpt.length > 160 ? excerpt.slice(0, 159).join('') + '…' : excerpt.join('')
      });
    }
    if (rows.length < 100) break;
  }
  return [...entries.values()].sort((a,b) => Date.parse(b.date) - Date.parse(a.date));
}

if (typeof module !== 'undefined') module.exports = {publishedReleases};
