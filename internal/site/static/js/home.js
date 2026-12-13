// Home page: the highlight carousel's buttons and dots, and the participants stepper.
// The carousel is a swipeable scroll-snap strip and the quote form a plain GET, so both work without this script.
(function () {
  var car = document.querySelector('.car');
  if (car) {
    var track = car.querySelector('.car__track');
    var slides = track.children;
    var dots = car.querySelector('.car__dots');
    var prev = car.querySelector('.car__prev');
    var next = car.querySelector('.car__next');
    var still = window.matchMedia('(prefers-reduced-motion: reduce)');
    var step = function () { return slides.length > 1 ? slides[1].offsetLeft - slides[0].offsetLeft : track.clientWidth; };
    var pages = function () { return Math.max(1, Math.round((track.scrollWidth - track.clientWidth) / step()) + 1); };
    var index = function () { return Math.min(pages() - 1, Math.round(track.scrollLeft / step())); };
    var go = function (i) { track.scrollTo({ left: i * step(), behavior: still.matches ? 'auto' : 'smooth' }); };
    var sync = function () {
      var now = index();
      Array.prototype.forEach.call(dots.children, function (d, i) { d.setAttribute('aria-current', i === now); });
      prev.disabled = track.scrollLeft < 4;
      next.disabled = track.scrollLeft > track.scrollWidth - track.clientWidth - 4;
    };
    var build = function () {
      dots.textContent = '';
      for (var i = 0; i < pages(); i++) {
        var b = document.createElement('button');
        b.type = 'button';
        b.setAttribute('aria-label', (document.documentElement.lang === 'en' ? 'Slide ' : 'Slaid ') + (i + 1));
        b.addEventListener('click', go.bind(null, i));
        dots.appendChild(b);
      }
      sync();
    };
    prev.hidden = next.hidden = false;
    prev.addEventListener('click', function () { go(Math.max(0, index() - 1)); });
    next.addEventListener('click', function () { go(Math.min(pages() - 1, index() + 1)); });
    track.addEventListener('scroll', sync, { passive: true });
    window.addEventListener('resize', build);
    window.addEventListener('load', build);
    build();
  }

  var pax = document.getElementById('participants');
  if (pax) {
    document.querySelectorAll('[data-step]').forEach(function (btn) {
      btn.hidden = false;
      btn.addEventListener('click', function () {
        pax.value = Math.min(500, Math.max(5, (parseInt(pax.value, 10) || 0) + Number(btn.dataset.step)));
      });
    });
  }
})();
