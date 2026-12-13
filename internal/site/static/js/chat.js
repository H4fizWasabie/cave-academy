// Enhancement for /ai-nlp-bots/{slug}. Without this file the page still works:
// the form is a plain POST + redirect and the sidebar is a list. Message text
// only ever goes in through textContent / createTextNode, never innerHTML.
// The words the script adds itself come from data-t-* attributes on [data-app]
// (bot.html), so they follow the page's language.
(function () {
  var app = document.querySelector('[data-app]');
  if (!app) return;
  var T = app.dataset; // tTyping, tCopy, tCopied, tRetry, tError, tOffline

  // ---------- Drawer (phones; from 1000px the sidebar is a column) ----------
  var side = document.getElementById('jea-side');
  var menu = app.querySelector('[data-open]');
  var main = app.querySelector('[data-main]');
  var wide = window.matchMedia('(min-width: 1000px)');

  function openDrawer() {
    app.classList.add('is-open');
    menu.setAttribute('aria-expanded', 'true');
    main.inert = true; // keep Tab inside the drawer
    side.querySelector('.side__close').focus();
  }
  function closeDrawer(restoreFocus) {
    if (!app.classList.contains('is-open')) return;
    app.classList.remove('is-open');
    menu.setAttribute('aria-expanded', 'false');
    main.inert = false;
    if (restoreFocus) menu.focus();
  }
  menu.addEventListener('click', openDrawer);
  Array.prototype.forEach.call(app.querySelectorAll('[data-close]'), function (b) {
    b.addEventListener('click', function () { closeDrawer(true); });
  });
  document.addEventListener('keydown', function (e) {
    if (e.key === 'Escape' && !(popup && popup.open)) closeDrawer(true);
  });
  wide.addEventListener('change', function () { closeDrawer(false); });

  // ---------- Subscription popup (only on a free account's page) ----------
  var popup = document.getElementById('jea-up');
  var canPopup = popup && typeof popup.showModal === 'function';
  function openPopup() {
    if (canPopup && !popup.open) popup.showModal(); // closing it returns focus to the trigger
  }
  if (canPopup) {
    popup.addEventListener('click', function (e) { if (e.target === popup) popup.close(); });
    Array.prototype.forEach.call(popup.querySelectorAll('[data-up-close]'), function (b) {
      b.addEventListener('click', function () { popup.close(); });
    });
    Array.prototype.forEach.call(app.querySelectorAll('[data-upgrade]'), function (b) {
      b.addEventListener('click', function (e) { e.preventDefault(); openPopup(); }); // without JS the link goes to /pelan
    });
    // A locked bot stays a real link (no JS: its page), but with JS the popup opens instead.
    Array.prototype.forEach.call(app.querySelectorAll('[data-lock-link]'), function (a) {
      a.addEventListener('click', function (e) { e.preventDefault(); openPopup(); });
    });
    if (app.hasAttribute('data-auto-popup')) openPopup();
  }

  // ---------- Copy buttons on assistant messages ----------
  var log = document.querySelector('[data-log]');
  var scroller = document.querySelector('[data-scroll]');
  var copyStatus = document.querySelector('[data-copy-status]');
  var canCopy = !!(navigator.clipboard && navigator.clipboard.writeText);
  function showCopy(root) {
    if (canCopy) Array.prototype.forEach.call(root.querySelectorAll('.msg__acts'), function (a) { a.hidden = false; });
  }
  if (log && canCopy) {
    showCopy(log);
    log.addEventListener('click', function (e) {
      var b = e.target.closest('.msg__copy');
      if (!b) return;
      var text = b.closest('.msg').querySelector('.msg__body').textContent;
      navigator.clipboard.writeText(text).then(function () {
        b.classList.add('is-done');
        b.querySelector('use').setAttribute('href', '#j-tick');
        copyStatus.textContent = '';
        setTimeout(function () { copyStatus.textContent = T.tCopied; }, 50);
        setTimeout(function () {
          b.classList.remove('is-done');
          b.querySelector('use').setAttribute('href', '#j-copy');
          copyStatus.textContent = '';
        }, 2000);
      });
    });
  }

  // ---------- Chat ----------
  var form = document.querySelector('[data-chat-form]');
  var limitBox = document.querySelector('[data-limit-box]');
  var composer = document.querySelector('[data-composer]');
  var chips = document.querySelector('[data-chips]');
  var welcome = document.querySelector('[data-welcome]');
  // The starters need JS (they fill and send the composer), so they are hidden until now.
  // The question limit may already be used up when the page loads: then no starters.
  if (chips) chips.hidden = !!(limitBox && !limitBox.hidden);
  if (scroller && log && !log.classList.contains('log--empty')) scroller.scrollTop = scroller.scrollHeight; // a conversation opens at its latest message
  if (!form) return;

  var input = form.elements.message;
  var send = form.querySelector('.send');
  var count = document.querySelector('[data-count]');
  var quota = document.querySelector('[data-quota]');
  var meter = document.querySelector('[data-meter]');
  var newSession = document.querySelector('[data-new-session]');
  var trim = document.querySelector('[data-trim]');
  var busy = false;

  // Same rules as formatBody in chat.go: **bold** (which may hold *italic*),
  // *italic* and bare http(s) links.
  var inline = /\*\*(?:[^*\n]|\*[^*\s][^*\n]*\*)+\*\*|\*[^*\s](?:[^*\n]*[^*\s])?\*|https?:\/\/[^\s<>"'*]+/g;
  function em(text) {
    var e = document.createElement('em');
    e.textContent = text;
    return e;
  }
  function fill(el, text) {
    var last = 0, m;
    inline.lastIndex = 0;
    while ((m = inline.exec(text))) {
      el.appendChild(document.createTextNode(text.slice(last, m.index)));
      var tok = m[0];
      last = m.index + tok.length;
      if (tok.slice(0, 2) === '**') {
        var b = document.createElement('strong');
        tok.slice(2, -2).split(/\*([^*\n]+)\*/).forEach(function (part, i) {
          b.appendChild(i % 2 ? em(part) : document.createTextNode(part));
        });
        el.appendChild(b);
      } else if (tok[0] === '*') {
        el.appendChild(em(tok.slice(1, -1)));
      } else {
        var link = tok.replace(/[.,;:!?)\]]+$/, '');
        last = m.index + link.length;
        var a = document.createElement('a');
        a.href = link;
        a.target = '_blank';
        a.rel = 'noopener noreferrer nofollow';
        a.textContent = link;
        el.appendChild(a);
      }
    }
    el.appendChild(document.createTextNode(text.slice(last)));
  }

  function svgIcon(id) {
    var ns = 'http://www.w3.org/2000/svg';
    var svg = document.createElementNS(ns, 'svg');
    svg.setAttribute('class', 'ji');
    svg.setAttribute('aria-hidden', 'true');
    var use = document.createElementNS(ns, 'use');
    use.setAttribute('href', '#' + id);
    svg.appendChild(use);
    return svg;
  }

  // kind: 'user', 'assistant' (text null = typing dots) or 'error'.
  function bubble(kind, text) {
    var row = document.createElement('div');
    row.className = 'msg msg--' + kind;
    var body = document.createElement('div');
    body.className = 'msg__body';
    if (text === null) {
      body.className += ' msg__typing';
      var hint = document.createElement('span');
      hint.className = 'sr-only';
      hint.textContent = T.tTyping;
      body.appendChild(hint);
      for (var i = 0; i < 3; i++) body.appendChild(document.createElement('i'));
    } else {
      fill(body, text);
    }
    if (kind === 'assistant') {
      var av = document.createElement('span');
      av.className = 'msg__av';
      av.setAttribute('aria-hidden', 'true');
      av.textContent = 'AJ';
      var colMain = document.createElement('div');
      colMain.className = 'msg__main';
      colMain.appendChild(body);
      if (text !== null) {
        var acts = document.createElement('div');
        acts.className = 'msg__acts';
        acts.hidden = !canCopy;
        var cp = document.createElement('button');
        cp.type = 'button';
        cp.className = 'msg__copy';
        cp.setAttribute('aria-label', T.tCopy);
        cp.appendChild(svgIcon('j-copy'));
        acts.appendChild(cp);
        colMain.appendChild(acts);
      }
      row.appendChild(av);
      row.appendChild(colMain);
    } else {
      row.appendChild(body);
    }
    log.classList.remove('log--empty');
    log.appendChild(row);
    if (kind === 'assistant' && text !== null) {
      // A reply: show its top, so the reader starts at the first line.
      scroller.scrollTop += row.getBoundingClientRect().top - scroller.getBoundingClientRect().top - 12;
    } else {
      scroller.scrollTop = scroller.scrollHeight;
    }
    return row;
  }

  function showLimit() {
    if (composer) composer.hidden = true;
    if (limitBox) limitBox.hidden = false;
    if (chips) chips.hidden = true;
  }

  function setCount(n) {
    if (typeof n !== 'number' || n < 0 || !count) return;
    var limit = count.getAttribute('data-limit');
    count.textContent = n + '/' + limit;
    if (quota) quota.textContent = n + '/' + limit;
    if (meter) meter.value = n;
    if (n === 0) showLimit();
  }

  // The first reply makes the session non-empty, so "Sesi baharu" is worth showing;
  // the bot remembers 6 questions (historyTurns in chat.go), so warn past that.
  function sessionChanged() {
    if (newSession) newSession.hidden = false;
    if (trim) trim.hidden = log.querySelectorAll('.msg--user:not(.msg--failed)').length <= 6;
  }

  function grow() {
    input.style.height = 'auto';
    if (input.scrollHeight) input.style.height = Math.min(input.scrollHeight, 180) + 'px'; // 0 while the composer is hidden
  }

  if (chips) {
    chips.addEventListener('click', function (e) {
      var b = e.target.closest('[data-example]');
      if (!b) return;
      if (busy || send.disabled) return;
      input.value = b.textContent;
      grow();
      form.requestSubmit();
    });
  }

  input.addEventListener('input', grow);
  input.addEventListener('keydown', function (e) {
    // Enter sends with a physical keyboard (Shift+Enter is a new line); on phones Enter stays a new line.
    if (e.key === 'Enter' && !e.shiftKey && !e.isComposing && window.matchMedia('(pointer: fine)').matches) {
      e.preventDefault();
      form.requestSubmit();
    }
  });
  grow();

  form.addEventListener('submit', function (e) {
    e.preventDefault();
    var text = input.value.trim();
    if (busy || !text) return;
    busy = true;
    send.disabled = true;
    if (chips) chips.hidden = true;
    if (welcome) welcome.hidden = true;
    var errBox = document.querySelector('.dock .jea-err');
    if (errBox) errBox.remove();
    Array.prototype.forEach.call(log.querySelectorAll('.msg--error, .msg--failed'), function (el) { el.remove(); });
    var mine = bubble('user', text);
    input.value = '';
    grow();
    var typing = bubble('assistant', null);

    function fail(msg) {
      typing.remove();
      mine.className += ' msg--failed'; // the retry sends it again: drop this copy then
      var row = bubble('error', msg);
      row.setAttribute('role', 'alert');
      var retry = document.createElement('button');
      retry.type = 'button';
      retry.className = 'msg__retry';
      retry.textContent = T.tRetry;
      retry.addEventListener('click', function () { form.requestSubmit(); });
      row.firstChild.appendChild(document.createElement('br'));
      row.firstChild.appendChild(retry);
      scroller.scrollTop = scroller.scrollHeight;
      input.value = text; // the question was not used up: let them retry
      grow();
    }

    // The question limit was hit: the limit box takes the composer's place and the
    // popup opens once. The question was not used up, so drop it from the log.
    function limited() {
      typing.remove();
      mine.remove();
      if (!log.querySelector('.msg')) {
        log.classList.add('log--empty');
        if (welcome) welcome.hidden = false;
      }
      input.value = text;
      grow();
      showLimit();
      openPopup();
    }

    fetch(form.getAttribute('action'), {
      method: 'POST',
      credentials: 'same-origin',
      headers: { 'Accept': 'application/json', 'Content-Type': 'application/x-www-form-urlencoded' },
      body: new URLSearchParams({ message: text }).toString()
    }).then(function (res) {
      return res.json().catch(function () { return {}; }).then(function (data) {
        return { status: res.status, ok: res.ok, data: data };
      });
    }).then(function (r) {
      if (r.status === 401 && r.data.login) { window.location.href = r.data.login; return; }
      if (r.status === 429 && r.data.remaining === 0) { setCount(0); limited(); return; }
      setCount(r.data.remaining);
      if (r.ok && r.data.reply) {
        typing.remove();
        bubble('assistant', r.data.reply);
        sessionChanged();
      } else {
        fail(r.data.error || T.tError);
      }
    }).catch(function () {
      fail(T.tOffline);
    }).then(function () {
      busy = false;
      send.disabled = false;
      if (!composer.hidden) input.focus();
    });
  });
})();
