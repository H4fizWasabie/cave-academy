// Home page: the Ask!Jea demo chat (the chips swap a sample question and reply) and the
// participants stepper. The quote form is a plain GET and works without this script.
(function () {
  // Sample exchanges, one per bot chip (same order as the doors).
  var demo = [
    ['Macam mana nak pastikan murid fokus dalam kelas?', 'Soalan yang baik. Boleh kongsi, murid tahun berapa dan bila mereka paling cepat hilang fokus? Dari situ kita pilih satu teknik kecil untuk dicuba esok.'],
    ['Pelanggan kata harga mahal. Bagaimana nak jawab?', 'Sebelum menjawab harga, cuba faham dahulu: "mahal" itu dibandingkan dengan apa? Mari kita latih satu soalan susulan yang tenang dan tidak mendesak.'],
    ['Dua orang pekerja saya selalu berkonflik. Bagaimana nak tangani?', 'Boleh saya tahu dahulu, konflik ini lebih kepada cara bekerja atau hubungan peribadi? Jawapan anda membantu saya cadangkan langkah pertama yang sesuai.'],
    ['Bila rasa terlalu banyak benda nak buat, macam mana nak mula?', 'Terima kasih kerana berkongsi. Jom tarik nafas perlahan dahulu. Kemudian tulis tiga perkara di fikiran anda sekarang, dan kita pilih satu yang paling kecil.']
  ];

  var chat = document.getElementById('chat');
  if (chat) {
    var q = chat.querySelector('[data-q]');
    var r = chat.querySelector('[data-reply]');
    var chips = chat.querySelectorAll('.chip');
    var still = window.matchMedia('(prefers-reduced-motion: reduce)').matches;
    var timer;
    chips.forEach(function (chip) {
      chip.addEventListener('click', function () {
        chips.forEach(function (c) { c.setAttribute('aria-pressed', c === chip); });
        var pair = demo[chip.dataset.i];
        q.textContent = pair[0];
        r.textContent = pair[1];
        clearTimeout(timer);
        if (still) return;
        chat.classList.add('is-typing');
        timer = setTimeout(function () { chat.classList.remove('is-typing'); }, 700);
      });
    });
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
