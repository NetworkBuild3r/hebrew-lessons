/* Scrambled pointed-Hebrew sentence builder (INIT-041/SPEC-003, RSCH-011 Layout C).
   Zero inline scripts, no dependencies. Chips hold pointed Hebrew only (no English).
   Tapping a bank chip moves it into the RTL build zone; tapping a placed chip returns it. */
(function (g) {
  "use strict";
  var D = g.document;
  if (!D) return;
  if (g.__sentenceBuild) return;
  g.__sentenceBuild = 1;

  function initWidget(root) {
    if (!root || root.getAttribute("data-sb-ready") === "1") return;
    root.setAttribute("data-sb-ready", "1");

    var items = Array.prototype.slice.call(root.querySelectorAll("[data-sb-item]"));
    if (!items.length) return;

    var idx = 0;

    function show(i) {
      idx = i;
      items.forEach(function (el, k) {
        if (k === idx) el.removeAttribute("hidden");
        else el.setAttribute("hidden", "");
      });
      var counter = root.querySelector("[data-sb-count]");
      if (counter) counter.textContent = (idx + 1) + " / " + items.length;
    }

    items.forEach(function (item, itemIdx) {
      var zone = item.querySelector("[data-sb-zone]");
      var bank = item.querySelector("[data-sb-bank]");
      var checkBtn = item.querySelector("[data-sb-check]");
      var resetBtn = item.querySelector("[data-sb-reset]");
      var nextBtn = item.querySelector("[data-sb-next]");
      var fb = item.querySelector("[data-sb-feedback]");
      var fbTitle = item.querySelector("[data-sb-fb-title]");
      var fbAnswer = item.querySelector("[data-sb-fb-answer]");
      var answer = (item.getAttribute("data-answer") || "").trim();
      var audioId = item.getAttribute("data-audio") || "";

      function syncButtons() {
        var placed = zone ? zone.querySelectorAll(".sb__chip").length : 0;
        if (checkBtn) checkBtn.disabled = placed === 0;
      }

      function clearFeedback() {
        if (!fb) return;
        fb.setAttribute("hidden", "");
        fb.classList.remove("feedback-right", "feedback-wrong");
      }

      function resetItem() {
        if (!zone || !bank) return;
        var chips = Array.prototype.slice.call(zone.querySelectorAll(".sb__chip"));
        chips.forEach(function (chip) {
          chip.setAttribute("data-placed", "0");
          bank.appendChild(chip);
        });
        clearFeedback();
        if (nextBtn) nextBtn.setAttribute("hidden", "");
        syncButtons();
      }

      item.addEventListener("click", function (ev) {
        var chip = ev.target && ev.target.closest ? ev.target.closest(".sb__chip") : null;
        if (chip && item.contains(chip)) {
          clearFeedback();
          if (chip.parentNode === bank) {
            chip.setAttribute("data-placed", "1");
            zone.appendChild(chip);
          } else {
            chip.setAttribute("data-placed", "0");
            bank.appendChild(chip);
          }
          syncButtons();
          return;
        }
        if (checkBtn && ev.target && ev.target.closest && ev.target.closest("[data-sb-check]")) {
          var built = Array.prototype.map.call(zone.querySelectorAll(".sb__chip"), function (c) {
            return (c.textContent || "").trim();
          }).join(" ");
          var ok = built === answer;
          if (fb) {
            fb.removeAttribute("hidden");
            fb.classList.remove("feedback-right", "feedback-wrong");
            fb.classList.add(ok ? "feedback-right" : "feedback-wrong");
          }
          if (fbTitle) fbTitle.textContent = ok ? "Correct" : "Not quite";
          if (fbAnswer) {
            if (ok) fbAnswer.setAttribute("hidden", "");
            else fbAnswer.removeAttribute("hidden");
          }
          if (nextBtn && items.length > 1) {
            nextBtn.removeAttribute("hidden");
          }
          if (audioId) {
            var audio = D.getElementById(audioId);
            if (audio && audio.play) {
              try {
                audio.currentTime = 0;
                var p = audio.play();
                if (p && p.catch) p.catch(function () {});
              } catch (e) {}
            }
          }
          return;
        }
        if (resetBtn && ev.target && ev.target.closest && ev.target.closest("[data-sb-reset]")) {
          resetItem();
          return;
        }
        if (nextBtn && ev.target && ev.target.closest && ev.target.closest("[data-sb-next]")) {
          var nextIdx = (itemIdx + 1) % items.length;
          show(nextIdx);
        }
      });

      syncButtons();
    });

    show(0);
  }

  function boot() {
    Array.prototype.forEach.call(D.querySelectorAll("[data-sentence-build]"), initWidget);
  }

  if (D.readyState === "loading") D.addEventListener("DOMContentLoaded", boot);
  else boot();
  D.addEventListener("htmx:afterSwap", boot);
})(window);
