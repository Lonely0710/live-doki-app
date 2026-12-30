// Each QR encodes https://jpop-live-calendar.pages.dev/download.html?platform={macos|windows}.
// Keep the public guide stable across releases, even for tickets generated offline.
async function ticketImage(platform, scan) {
  const qr = new Image();
  qr.src = 'art/qr-' + platform + '.png';
  const icon = $('#pass-icon');
  await Promise.all([qr.decode(), icon.decode(), document.fonts.ready]);

  const canvas = document.createElement('canvas');
  canvas.width = 1200;
  canvas.height = 1200;
  const c = canvas.getContext('2d');
  c.scale(3, 3);
  const style = getComputedStyle(document.body);
  const css = key => style.getPropertyValue('--' + key).trim();
  const ink = css('ink'), paper = css('paper'), coral = css('coral'), mono = css('mono');
  const box = (x,y,w,h,r,color) => {
    c.fillStyle = color;
    c.beginPath();
    c.roundRect(x,y,w,h,r);
    c.fill();
  };
  const print = (text,x,y,font,color=ink,align='left') => {
    c.font = font;
    c.fillStyle = color;
    c.textAlign = align;
    c.fillText(text,x,y);
  };

  // Draw one continuous paper outline, including the two punched semicircles.
  box(0,0,400,400,0,paper);
  c.save();
  c.shadowOffsetY = 22;
  c.shadowBlur = 44;
  c.shadowColor = '#65441e27';
  c.beginPath();
  c.moveTo(44,24);
  c.arcTo(376,24,376,44,20);
  c.arc(376,250,11,-Math.PI/2,Math.PI/2,true);
  c.arcTo(376,376,356,376,20);
  c.arcTo(24,376,24,356,20);
  c.arc(24,250,11,Math.PI/2,-Math.PI/2,true);
  c.arcTo(24,24,44,24,20);
  c.fillStyle = css('white');
  c.fill();
  c.restore();
  c.letterSpacing = '1.5px';
  print('ADMIT ONE',48,59,'500 12px '+mono,'#71675f');
  c.letterSpacing = '0px';
  print($('#version').textContent,352,59,'700 13px '+mono,css('action'),'right');
  c.drawImage(icon,48,84,68,68);
  const brand = '800 38px '+css('brand');
  c.letterSpacing = '-1px';
  print('Live',132,119,brand);
  print('Doki',132+c.measureText('Live').width,119,brand,coral);
  c.letterSpacing = '0px';
  print($('#support').textContent,132,144,'12px '+mono,'#665c53');

  box(52,181,304,48,0,ink);
  box(48,177,304,48,0,ink);
  const label = $('#download').textContent;
  const font = '600 16px '+mono;
  c.font = font;
  const left = 200-(c.measureText(label).width+32)/2;
  c.save();
  c.translate(left,190);
  c.scale(22/24,22/24);
  c.fillStyle = paper;
  c.fill(new Path2D($('#download svg path').getAttribute('d')));
  c.restore();
  print(label,left+32,207,font,paper);

  c.setLineDash([4,3]);
  c.strokeStyle = css('mist');
  c.lineWidth = 1.5;
  c.beginPath();
  c.moveTo(38,250);
  c.lineTo(362,250);
  c.stroke();
  c.imageSmoothingEnabled = false;
  const size = qr.naturalWidth*2;
  c.drawImage(qr,352-size,313-size/2,size,size);
  print(scan,48,290,'700 16px '+css('ui'));
  print($('#format').textContent,48,313,'12px '+mono,'#665c53');
  let x = 48;
  for (const width of '212114231112131132111412314131213112111412213314211121313222412113112121112311') {
    const w = Number(width);
    c.fillStyle = ink;
    c.fillRect(x,328,w,20);
    x += w + 1;
  }
  return new Promise((resolve,reject) => canvas.toBlob(
    blob => blob ? resolve(blob) : reject(new Error('PNG export failed')), 'image/png'
  ));
}

function setupTicketSharing(current) {
  const dialog = $('#share-card'), preview = $('#ticket-preview');
  const open = $('#share-link'), send = $('#send-ticket'), save = $('#save-ticket');
  const status = $('#share-status');
  let file;
  open.onclick = async () => {
    const {platform, strings} = current();
    open.disabled = true;
    $('#feedback').textContent = '';
    $('#manual-link').hidden = true;
    try {
      const blob = await ticketImage(platform, strings.scan);
      if (current().platform !== platform || current().strings !== strings) return;
      const version = $('#version').textContent;
      const name = 'LiveDoki-' + version + '-' + platform + '.png';
      save.download = name;
      preview.alt = 'LiveDoki ' + version + ' / ' + $('#support').textContent + ' / ' + strings.scan;
      preview.src = save.href = URL.createObjectURL(blob);
      send.hidden = true;
      if (navigator.share && navigator.canShare) {
        // Embedded browsers can deny file sharing while still supporting downloads.
        try {
          file = new File([blob],name,{type:'image/png'});
          send.hidden = !navigator.canShare({files:[file]});
        } catch { file = null; }
      }
      status.textContent = '';
      dialog.showModal();
    } catch {
      $('#feedback').textContent = strings.imageError;
    } finally {
      open.disabled = false;
    }
  };
  // Open the native sheet on a fresh user gesture, after encoding has finished.
  send.onclick = async () => {
    try {
      await navigator.share({title:'LiveDoki', files:[file]});
    } catch (error) {
      if (error.name !== 'AbortError') status.textContent = current().strings.shareError;
    }
  };
  $('#close-share').onclick = () => dialog.close();
  dialog.onclick = event => {
    if (event.target !== dialog) return;
    const r = dialog.getBoundingClientRect();
    if (event.clientX < r.left || event.clientX > r.right ||
        event.clientY < r.top || event.clientY > r.bottom) dialog.close();
  };
  dialog.onclose = () => {
    URL.revokeObjectURL(preview.src);
    preview.removeAttribute('src');
    save.removeAttribute('href');
    file = null;
    open.focus({preventScroll:true});
  };
}
