const copy = {
  zh: {
    copyLink:"复制下载链接", share:"分享票根", save:"保存图片", send:"分享图片", scan:"扫码下载", close:"关闭", shareError:"分享失败，可以先保存图片。", imageError:"票根生成失败，请重试或复制下载链接。", copied:"链接已复制，可以发到电脑上打开。", manualCopy:"长按下方链接即可复制。",
    title:'下载 LiveDoki', desc:'下载并安装适用于 macOS 或 Windows 的 LiveDoki。',
    home:'返回首页', guide:'安装指南', notes:'发行说明', portable:'免安装版',
    get:'下载', fallback:'前往 GitHub 下载', unavailable:'在 Releases 中查看安装包',
    verify:'安装前可用同一发行版的 SHA256SUMS.txt 校验文件。后续可在菜单栏或系统托盘中选择「检查更新…」。',
    macos:['下载适用于 Apple Silicon 的 .dmg 文件，双击打开。','把左侧的应用图标拖到右侧的「应用程序」文件夹。','推出磁盘映像，在「应用程序」中打开 {app}。'],
    windows:['下载安装程序，文件名以 -setup.exe 结尾。','打开安装程序，选择安装位置，按提示完成安装。','从开始菜单打开 {app}。使用免安装版时，直接运行 .exe 文件。']
  },
  ja: {
    copyLink:"リンクをコピー", share:"チケットを共有", save:"画像を保存", send:"画像を共有", scan:"スキャンして入手", close:"閉じる", shareError:"共有できませんでした。画像を保存してください。", imageError:"画像を作成できませんでした。もう一度試すかリンクをコピーしてください。", copied:"リンクをコピーしました。パソコンで開けます。", manualCopy:"下のリンクを長押ししてコピーしてください。",
    title:'LiveDoki をダウンロード', desc:'macOS 版と Windows 版のダウンロードとインストール手順。',
    home:'ホームに戻る', guide:'インストール手順', notes:'リリースノート', portable:'ポータブル版',
    get:'ダウンロード', fallback:'GitHub で入手', unavailable:'Releases でファイルを確認してください',
    verify:'同じリリースの SHA256SUMS.txt でファイルを照合できます。次回からはメニューバーまたはタスクトレイで「アップデートを確認…」を選択してください。',
    macos:['Apple Silicon 用の .dmg をダウンロードし、ダブルクリックして開きます。','左側のアプリアイコンを右側の「アプリケーション」フォルダにドラッグします。','ディスクイメージを取り出し、「アプリケーション」から {app} を起動します。'],
    windows:['ファイル名が -setup.exe で終わるインストーラーをダウンロードします。','インストーラーを開き、インストール先を選んで手順に従います。','スタートメニューから {app} を起動します。ポータブル版は .exe を直接実行できます。']
  },
  en: {
    copyLink:"Copy download link", share:"Share ticket", save:"Save image", send:"Share image", scan:"Scan to download", close:"Close", shareError:"Couldn’t share. Try saving the image.", imageError:"Couldn’t create the ticket. Try again or copy the link.", copied:"Link copied. Open it on your computer.", manualCopy:"Press and hold the link below to copy it.",
    title:'Download LiveDoki', desc:'Get LiveDoki for macOS or Windows and follow the installation guide.',
    home:'Back to home', guide:'Installation guide', notes:'Release notes', portable:'Portable version',
    get:'Download', fallback:'Get it on GitHub', unavailable:'See Releases for available files',
    verify:'Check your file against SHA256SUMS.txt from the same release. For future updates, choose “Check for Updates…” in the menu bar or system tray.',
    macos:['Download the Apple Silicon .dmg and double-click to open it.','Drag the app icon on the left into the Applications folder on the right.','Eject the disk image and open {app} from Applications.'],
    windows:['Download the installer ending in -setup.exe.','Open the installer, choose a destination and follow the prompts.','Open {app} from the Start menu. For a portable installation, run the standalone .exe instead.']
  }
};
const platforms = {
  macos: {name:'macOS', support:'13+ / Apple Silicon', format:'ARM64 / DMG'},
  windows: {name:'Windows', support:'10 / 11 x64', format:'X64 / EXE'}
};
let platform = ['macos','windows'].includes(params.get('platform'))
  ? params.get('platform') : (/Windows/i.test(navigator.userAgent) ? 'windows' : 'macos');
const mirror = JSON.parse($('#mirror').textContent);
let release = mirror;

// Use only assets listed in the release. Older versions used another file prefix.
function asset(suffix) {
  return release?.assets.find(file => file.name === suffix || file.name.endsWith('-' + suffix));
}
function githubFile(file) {
  return GITHUB + '/releases/download/' + encodeURIComponent(release.tag_name) + '/' + encodeURIComponent(file.name);
}
function mirrored(file) {
  return Boolean(file && mirror);
}
function link(element, file) {
  element.hidden = !file;
  if (file) element.href = mirrored(file)
    ? 'downloads/' + release.tag_name + '/' + file.name
    : githubFile(file);
  else element.removeAttribute('href');
}
const manualLink = $('#manual-link');
const feedback = $('#feedback');
function showLink(url) {
  if ($('#download').href !== url) return;
  feedback.textContent = copy[LANG].manualCopy;
  manualLink.value = url;
  manualLink.hidden = false;
  manualLink.focus();
  manualLink.select();
}
$('#copy-link').onclick = async () => {
  const url = $('#download').href;
  try {
    await navigator.clipboard.writeText(url);
    if ($('#download').href !== url) return;
    manualLink.hidden = true;
    feedback.textContent = copy[LANG].copied;
  } catch { showLink(url); }
};
function renderGuide() {
  const t = copy[LANG], system = platforms[platform], windows = platform === 'windows';
  translate(t);
  document.querySelectorAll('[data-platform]').forEach(button => {
    button.setAttribute('aria-pressed', String(button.dataset.platform === platform));
  });
  $('#support').textContent = system.name + ' ' + system.support;
  $('#close-share').setAttribute('aria-label', t.close);
  const version = release?.tag_name.replace(/^v/,'');
  const file = asset(windows ? 'windows-amd64-' + version + '-setup.exe' : 'darwin-arm64-' + version + '.dmg');
  $('.handoff').hidden = !file;
  feedback.textContent = '';
  manualLink.hidden = true;
  manualLink.value = '';
  manualLink.setAttribute('aria-label', t.copyLink);
  const app = file?.name.startsWith('jpop-live-calendar-') ? 'Live Calendar' : 'LiveDoki';
  $('#steps').replaceChildren(...t[platform].map(text => {
    const li = document.createElement('li');
    li.textContent = text.replace('{app}', app);
    return li;
  }));
  const size = file?.size ? (file.size / 1e6).toFixed(1) + ' MB' : '';
  $('#format').textContent = size ? system.format + ' / ' + size : system.format;
  const button = $('#download');
  button.classList.toggle('download-icon', Boolean(file));
  button.classList.toggle('out-link', !file);
  const notes = GITHUB + '/releases/' + (release ? 'tag/' + encodeURIComponent(release.tag_name) : 'latest');
  $('#notes').href = notes;
  $('#version').textContent = release?.tag_name || 'GitHub Releases';
  $('#backup').hidden = !mirrored(file);
  if (mirrored(file)) $('#backup').href = githubFile(file);
  if (file) {
    link(button, file);
    const logo = $('.switch [aria-pressed=true] svg').cloneNode(true);
    button.replaceChildren(logo, t.get + ' ' + (windows ? '.exe' : '.dmg'));
    button.title = file.name;
    $('#file').hidden = true;
  } else {
    button.href = notes;
    button.textContent = t.fallback;
    button.removeAttribute('title');
    $('#file').hidden = false;
    $('#file').textContent = t.unavailable;
  }
  link($('#portable'), windows && asset('windows-amd64-' + version + '.exe'));
  link($('#checksum'), asset('SHA256SUMS.txt'));
}
$('.switch').onclick = event => {
  const button = event.target.closest('[data-platform]');
  if (!button) return;
  platform = button.dataset.platform;
  setParam('platform', platform);
  renderGuide();
};
setupTicketSharing(() => ({platform, strings:copy[LANG]}));
setupLanguages(renderGuide);
// A mirrored guide always refers to the verified assets of its deployment.
if (!mirror) api('releases/latest').then(result => {
  if (result && /^v?\d+\.\d+\.\d+$/.test(result.tag_name) && Array.isArray(result.assets)) {
    release = result;
    renderGuide();
  }
});
