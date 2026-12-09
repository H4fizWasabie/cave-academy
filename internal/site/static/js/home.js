// Home page badge: the stepper buttons, and the live count and area on the badge head.
// The form is a plain GET and works without this script.
(function () {
  var input = document.getElementById('participants');
  var count = document.getElementById('count-out');
  var area = document.getElementById('area-out');
  if (!input || !count || !area) return;

  function clamp(n) { return Math.max(5, Math.min(500, n)); }

  function showCount() {
    count.textContent = clamp(parseInt(input.value, 10) || 5);
    count.classList.remove('bump');
    void count.offsetWidth; // restart the animation
    count.classList.add('bump');
  }

  function showArea() {
    var picked = document.querySelector('input[name="training_area"]:checked');
    if (picked) area.textContent = picked.value;
  }

  document.querySelectorAll('[data-step]').forEach(function (btn) {
    btn.hidden = false;
    btn.addEventListener('click', function () {
      input.value = clamp((parseInt(input.value, 10) || 0) + Number(btn.dataset.step));
      showCount();
    });
  });
  input.addEventListener('input', showCount);
  document.querySelectorAll('input[name="training_area"]').forEach(function (radio) {
    radio.addEventListener('change', showArea);
  });
  // The browser may restore a previous choice on back/forward.
  count.textContent = clamp(parseInt(input.value, 10) || 5);
  showArea();
})();
