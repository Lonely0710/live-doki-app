const ICON_GO = 'data:image/svg+xml;base64,PHN2ZyBmaWxsPSJ3aGl0ZSIgcm9sZT0iaW1nIiB2aWV3Qm94PSIwIDAgMjQgMjQiIHhtbG5zPSJodHRwOi8vd3d3LnczLm9yZy8yMDAwL3N2ZyI+PHRpdGxlPkdvPC90aXRsZT48cGF0aCBkPSJNMS44MTEgMTAuMjMxYy0uMDQ3IDAtLjA1OC0uMDIzLS4wMzUtLjA1OWwuMjQ2LS4zMTVjLjAyMy0uMDM1LjA4MS0uMDU4LjEyOC0uMDU4aDQuMTcyYy4wNDYgMCAuMDU4LjAzNS4wMzUuMDdsLS4xOTkuMzAzYy0uMDIzLjAzNi0uMDgyLjA3LS4xMTcuMDd6TS4wNDcgMTEuMzA2Yy0uMDQ3IDAtLjA1OS0uMDIzLS4wMzUtLjA1OGwuMjQ1LS4zMTZjLjAyMy0uMDM1LjA4Mi0uMDU4LjEyOS0uMDU4aDUuMzI4Yy4wNDcgMCAuMDcuMDM1LjA1OC4wN2wtLjA5My4yOGMtLjAxMi4wNDctLjA1OC4wNy0uMTA1LjA3em0yLjgyOCAxLjA3NWMtLjA0NyAwLS4wNTktLjAzNS0uMDM1LS4wN2wuMTYzLS4yOTJjLjAyMy0uMDM1LjA3LS4wNy4xMTctLjA3aDIuMzM3Yy4wNDcgMCAuMDcuMDM1LjA3LjA4MmwtLjAyMy4yOGMwIC4wNDctLjA0Ny4wODItLjA4Mi4wODJ6bTEyLjEyOS0yLjM2Yy0uNzM2LjE4Ny0xLjIzOS4zMjctMS45NjMuNTE0LS4xNzYuMDQ2LS4xODcuMDU4LS4zNC0uMTE3LS4xNzQtLjE5OS0uMzAzLS4zMjctLjU0OC0uNDQ0LS43MzctLjM2Mi0xLjQ1LS4yNTctMi4xMTUuMTc1LS43OTUuNTE0LTEuMjA0IDEuMjc0LTEuMTkyIDIuMjIuMDExLjkzNS42NTQgMS43MDYgMS41NzcgMS44MzUuNzk1LjEwNSAxLjQ2LS4xNzUgMS45ODctLjc3LjEwNS0uMTMuMTk4LS4yNy4zMTUtLjQzNEgxMC40N2MtLjI0NSAwLS4zMDQtLjE1Mi0uMjIyLS4zNS4xNTItLjM2Mi40MzItLjk3LjU5Ni0xLjI3NGEuMzE1LjMxNSAwIDAxLjI5Mi0uMTg3aDQuMjUzYy0uMDIzLjMxNi0uMDIzLjYzMS0uMDcuOTQ3YTQuOTgzIDQuOTgzIDAgMDEtLjk1OCAyLjI5Yy0uODQxIDEuMTEtMS45NCAxLjgtMy4zMyAxLjk4Ni0xLjE0NS4xNTItMi4yMDktLjA3LTMuMTQzLS43Ny0uODY1LS42NTUtMS4zNTYtMS41Mi0xLjQ4NC0yLjU5NS0uMTUyLTEuMjc0LjIyMi0yLjQxOS45OTMtMy40MjQuODMtMS4wODYgMS45MjgtMS43NzYgMy4yNzItMi4wMiAxLjA5OC0uMiAyLjE1LS4wNyAzLjA5Ni41NzEuNjIuNDEgMS4wNjMuOTcgMS4zNTYgMS42NDguMDcuMTA1LjAyMy4xNjQtLjExNy4ybTMuODY4IDYuNDYxYy0xLjA2NC0uMDI0LTIuMDM0LS4zMjgtMi44NTItMS4wMjlhMy42NjUgMy42NjUgMCAwMS0xLjI2Mi0yLjI1NWMtLjIxLTEuMzIuMTUyLTIuNDg5Ljk0Ny0zLjUyOS44NTMtMS4xMjIgMS44ODEtMS43MDYgMy4yNzItMS45NSAxLjE5Mi0uMjEgMi4zMTQtLjA5NSAzLjMzLjU5NS45MjMuNjMgMS40OTYgMS40ODQgMS42NDggMi42MDUuMTk4IDEuNTc4LS4yNTcgMi44NjMtMS4zNDQgMy45NjItLjc3MS43ODMtMS43MTggMS4yNzMtMi44MDUgMS40OTUtLjMxNS4wNi0uNjMuMDctLjkzNC4xMDZ6bTIuNzgtNC43MmMtLjAxMS0uMTUzLS4wMTEtLjI3LS4wMzQtLjM4Ny0uMjEtMS4xNTctMS4yNzQtMS44MS0yLjM4NC0xLjU1NC0xLjA4Ny4yNDUtMS43ODguOTM1LTIuMDQ1IDIuMDMzLS4yMS45MTIuMjM0IDEuODM1IDEuMDc1IDIuMjEuNjQzLjI4IDEuMjg1LjI0NCAxLjkwNS0uMDcuOTIzLS40OCAxLjQyNS0xLjIyOCAxLjQ4NC0yLjIzM3oiLz48L3N2Zz4=';
const ICON_APPLE = 'data:image/svg+xml;base64,PHN2ZyBmaWxsPSJ3aGl0ZSIgcm9sZT0iaW1nIiB2aWV3Qm94PSIwIDAgMjQgMjQiIHhtbG5zPSJodHRwOi8vd3d3LnczLm9yZy8yMDAwL3N2ZyI+PHRpdGxlPkFwcGxlPC90aXRsZT48cGF0aCBkPSJNMTIuMTUyIDYuODk2Yy0uOTQ4IDAtMi40MTUtMS4wNzgtMy45Ni0xLjA0LTIuMDQuMDI3LTMuOTEgMS4xODMtNC45NjEgMy4wMTQtMi4xMTcgMy42NzUtLjU0NiA5LjEwMyAxLjUxOSAxMi4wOSAxLjAxMyAxLjQ1NCAyLjIwOCAzLjA5IDMuNzkyIDMuMDM5IDEuNTItLjA2NSAyLjA5LS45ODcgMy45MzUtLjk4NyAxLjgzMSAwIDIuMzUuOTg3IDMuOTYuOTQ4IDEuNjM3LS4wMjYgMi42NzYtMS40OCAzLjY3Ni0yLjk0OCAxLjE1Ni0xLjY4OCAxLjYzNi0zLjMyNSAxLjY2Mi0zLjQxNS0uMDM5LS4wMTMtMy4xODItMS4yMjEtMy4yMi00Ljg1Ny0uMDI2LTMuMDQgMi40OC00LjQ5NCAyLjU5Ny00LjU1OS0xLjQyOS0yLjA5LTMuNjIzLTIuMzI0LTQuMzktMi4zNzYtMi0uMTU2LTMuNjc1IDEuMDktNC42MSAxLjA5ek0xNS41MyAzLjgzYy44NDMtMS4wMTIgMS40LTIuNDI3IDEuMjQ1LTMuODMtMS4yMDcuMDUyLTIuNjYyLjgwNS0zLjUzMiAxLjgxOC0uNzguODk2LTEuNDU0IDIuMzM4LTEuMjczIDMuNzE0IDEuMzM4LjEwNCAyLjcxNS0uNjg4IDMuNTU5LTEuNzAxIi8+PC9zdmc+';
// Match the original Verdana badge metrics, independently of the ticket type.
const BADGE_W = {' ':3.6,'.':3.6,',':3.6,':':4.4,';':4.4,'/':4.6,'|':3.1,'-':4.4,'+':7.3,'%':10.2,'(':4.6,')':4.6,'&':8.4};
const badgeW = ch => BADGE_W[ch] ?? (/[A-Z]/.test(ch) ? 7.6 : /[0-9]/.test(ch) ? 6.7 : 6.3);
const textW = s => [...s].reduce((w,ch)=>w+badgeW(ch),0);
const badgeTilt = i => (i * 37 % 9 - 4) * .9;
function badge(label, value, opt, tilt) {
  const icon = 19; // 14px mark plus the gap before the label
  const lw = Math.round(textW(label)) + 12 + icon, vw = Math.round(textW(value)) + 12;
  const esc = s => String(s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;');
  const w = lw + vw;
  const sticker = tilt !== undefined;
  const box = sticker ? `width="${w+5}" height="34" viewBox="0 0 ${w+5} 34"` : `width="${w}" height="20" viewBox="0 0 ${w} 20"`;
  const title = esc(label)+': '+esc(value);
  // README images cannot use the site's CSS. Leave room for both the tilt and the offset shadow.
  const frame = sticker ?
    `<defs><clipPath id="edge"><rect width="${w}" height="20" rx="2.5"/></clipPath></defs>`+
    `<g transform="translate(1.5 5.5) rotate(${tilt} ${w/2} 10)">`+
    `<rect x="1.7" y="2.5" width="${w}" height="20" rx="2.5" fill="#2e2a28" opacity=".25"/><g clip-path="url(#edge)">` : '';
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" ${box} role="img" aria-label="${title}"><title>${title}</title>${frame}`+
    `<rect width="${w}" height="20" fill="${opt.labelBg||'#555'}"/><rect x="${lw}" width="${vw}" height="20" fill="${opt.bg||'#2e2a28'}"/>`+
    `<g fill="#fff" text-anchor="middle" font-family="Verdana,Geneva,DejaVu Sans,sans-serif" text-rendering="geometricPrecision" font-size="110">`+
    (opt.backing ? '<rect x="4" y="2" width="16" height="16" rx="4" fill="#fff"/>' : '')+
    `<image x="5" y="3" width="14" height="14" href="${opt.icon}"/>` +
    `<text x="${((icon+lw)/2*10).toFixed(0)}" y="140" textLength="${Math.round(textW(label))*10}" transform="scale(.1)">${esc(label)}</text>`+
    `<text x="${((lw+vw/2)*10).toFixed(0)}" y="140" textLength="${Math.round(textW(value))*10}" transform="scale(.1)">${esc(value)}</text></g>`;
  return svg + (sticker ? '</g></g>' : '') + '</svg>';
}

const ICON_WINDOWS = 'data:image/svg+xml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAxNCAxNCI+PHBhdGggZmlsbD0id2hpdGUiIGQ9Ik0xIDFoNS41djUuNUgxek03LjUgMUgxM3Y1LjVINy41ek0xIDcuNWg1LjVWMTNIMXpNNy41IDcuNUgxM1YxM0g3LjV6Ii8+PC9zdmc+';
const KUBAI = 'https://github.com/kubai087/kubai-icons';
const JELLY = 'https://madeofjelly.com';
const AWESOME_MYGO = 'https://awesomemygo.dev/apps/live-calendar';

// Only the website's release and repository statistics are computed at runtime.
// Static badges also render as self-contained SVGs for the three READMEs.
function versionBadge(version) {
  return ['version', version, {icon:'badges/tag.png', labelBg:'#2e2a28', bg:'#e85a3a'}];
}
const staticBadges = {
  license: ['license', 'MIT', {icon:'badges/license.png', bg:'#2e2a28', href:'/blob/main/LICENSE'}],
  go: ['Go', '1.27.3+', {icon:ICON_GO, bg:'#00add8', href:'https://go.dev'}],
  mygo: ['MyGo', 'v0.8.3', {icon:'assets/credits/mygo.png', href:'https://github.com/egoist/mygo', labelBg:'#2e2a28', bg:'#3d86f5'}],
  mac: ['macOS', '13+', {icon:ICON_APPLE, bg:'#000000'}],
  windows: ['Windows', '10 | 11', {icon:ICON_WINDOWS, bg:'#0078d4'}],
  robots: ['robots.txt', 'RFC 9309', {icon:'badges/robots.png', bg:'#22b05e'}],
  kubai: ['Kubai Icons', 'MIT', {icon:'assets/credits/kubai.png', backing:true, labelBg:'#2e2a28', bg:'#6654ca', href:KUBAI}],
  jelly: ['Jelly Icons', 'MIT', {icon:'assets/credits/jelly.png', labelBg:'#2e2a28', bg:'#d82c5d', href:JELLY}],
  awesome: ['Awesome MyGo', 'listed', {icon:'assets/credits/awesome-mygo.png', labelBg:'#2e2a28', bg:'#2479ce', href:AWESOME_MYGO}],
  prs: ['PRs', 'welcome', {icon:'badges/pr.png', bg:'#22b05e', href:'/pulls'}],
};

if (typeof module !== 'undefined') module.exports = {badge, badgeTilt, versionBadge, staticBadges};
