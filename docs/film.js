function setupStickerFilm() {
  const film = $('#film');
  const video = $('#sticker-video');
  const toggle = $('#film-toggle');
  const audio = $('#film-audio');
  const seek = $('#film-position');
  const clock = $('#film-clock');
  const size = $('#film-size');
  const bar = film.querySelector('.film-bar');
  const status = film.querySelector('.film-status');
  const reduced = matchMedia('(prefers-reduced-motion: reduce)');
  let text, visible = false, userPaused = false;

  video.muted = true;

  let hideTimer;
  function showControls() {
    clearTimeout(hideTimer);
    film.classList.remove('idle');
    if (!video.error) hideTimer = setTimeout(() => film.classList.add('idle'), 2000);
  }
  film.addEventListener('pointermove', event => {
    if (event.pointerType === 'mouse') showControls();
  });
  for (const event of ['pointerdown','pointerup','focusin','keydown','input']) {
    bar.addEventListener(event, showControls);
  }
  // A loop can fire "playing" again without a user action. Keep the bar hidden.
  for (const event of ['play','pause','ended','volumechange','error']) {
    video.addEventListener(event, showControls);
  }

  function button(control, icon, label) {
    control.firstElementChild.className = 'icon film-' + icon;
    control.setAttribute('aria-label', label);
    control.title = label;
  }

  function update() {
    if (!text) return;
    if (video.ended) button(toggle, 'replay', text.again);
    else if (video.paused) button(toggle, 'play', text.play);
    else button(toggle, 'pause', text.pause);
    button(audio, video.muted ? 'muted' : 'sound', video.muted ? text.sound : text.mute);
    audio.querySelector('.sound-label').textContent = audio.title;
    const full = document.fullscreenElement === film;
    button(size, full ? 'shrink' : 'expand', full ? text.shrink : text.expand);
    status.hidden = !video.error;
    status.textContent = video.error ? text.error : '';
  }

  const stamp = seconds => '0:' + String(Math.floor(seconds)).padStart(2, '0');
  let frame;
  function progress() {
    const duration = video.duration || 9.3;
    const t = video.currentTime;
    seek.value = t;
    seek.style.setProperty('--played', (100 * t / duration) + '%');
    const time = stamp(t) + ' / ' + stamp(duration);
    if (clock.textContent !== time) {
      clock.textContent = time;
      seek.setAttribute('aria-valuetext', time);
    }
    cancelAnimationFrame(frame);
    if (!video.paused && !video.ended) frame = requestAnimationFrame(progress);
  }

  async function play() {
    if (video.error) video.load();
    if (video.ended) video.currentTime = 0;
    try {
      await video.play();
    } catch (err) {
      // A browser can refuse audible autoplay after a tab change.
      if (err.name === 'NotAllowedError' && !video.muted && visible && !document.hidden && !userPaused) {
        video.muted = true;
        await video.play().catch(update);
      }
      update();
    }
  }

  function togglePlay() {
    userPaused = !video.paused;
    if (userPaused) video.pause();
    else play();
  }
  toggle.onclick = togglePlay;
  video.onclick = () => {
    // A tap on the bare picture should reveal the controls without pausing.
    if (film.classList.contains('idle')) showControls();
    else togglePlay();
  };
  audio.onclick = () => {
    video.muted = !video.muted;
    if (!video.muted && video.paused) {
      userPaused = false;
      play();
    }
  };
  seek.oninput = () => {
    video.currentTime = seek.valueAsNumber;
    progress();
  };
  size.hidden = !(document.fullscreenEnabled || video.webkitEnterFullscreen);
  size.onclick = async () => {
    try {
      if (document.fullscreenElement === film) await document.exitFullscreen();
      else if (document.fullscreenEnabled) await film.requestFullscreen();
      else video.webkitEnterFullscreen();
    } catch {
      // Keep the inline controls usable when fullscreen is restricted.
      size.hidden = true;
    }
  };

  for (const event of ['play','pause','ended','volumechange','error','emptied']) {
    video.addEventListener(event, update);
  }
  for (const event of ['playing','pause','seeked']) {
    video.addEventListener(event, progress);
  }
  document.addEventListener('fullscreenchange', () => {
    update();
    showControls();
  });

  // Separate start and stop thresholds prevent flicker near the viewport edge.
  function syncPlayback() {
    if (document.hidden || !visible) video.pause();
    else {
      showControls();
      if (!userPaused && !reduced.matches && video.paused) play();
    }
  }
  const observer = new IntersectionObserver(entries => {
    const ratio = entries[entries.length - 1].intersectionRatio;
    if (ratio < 0.3) {
      visible = false;
      video.pause();
    } else if (!visible && ratio >= 0.5) {
      visible = true;
      syncPlayback();
    }
  }, {threshold:[0, 0.3, 0.5]});
  observer.observe(video);
  document.addEventListener('visibilitychange', () => {
    if (!video.ended) syncPlayback();
  });
  reduced.addEventListener('change', () => {
    if (reduced.matches) video.pause();
    else syncPlayback();
  });

  return strings => {
    text = strings;
    film.setAttribute('aria-label', text.title);
    video.setAttribute('aria-label', text.description);
    seek.setAttribute('aria-label', text.seek);
    update();
  };
}
