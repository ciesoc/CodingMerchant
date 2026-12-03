/**
 * Coding Merchant Native JS Algorithm Visualization Engine
 */
(function (global) {
  'use strict';

  class AlgorithmVisualizer {
    constructor(opts) {
      this.barsEl = opts.barsEl;
      this.stepCounterEl = opts.stepCounterEl;
      this.varsEl = opts.varsEl;
      this.logEl = opts.logEl;
      this.scrubberEl = opts.scrubberEl;
      this.playBtnEl = opts.playBtnEl;

      this.steps = [];
      this.currentIndex = 0;
      this.timer = null;
      this.speed = 1;
      this.playing = false;
      this.baseIntervalMS = 450;
    }

    load(steps, initialArray) {
      this.pause();
      if (Array.isArray(steps) && steps.length > 0) {
        this.steps = steps;
      } else if (Array.isArray(initialArray) && initialArray.length > 0) {
        this.steps = [{
          step: 0,
          type: 'init',
          array: initialArray.slice(),
          active: [],
          sorted: [],
          pivot: -1,
          vars: { n: initialArray.length },
          message: 'Ready'
        }];
      } else {
        this.steps = [];
      }

      this.currentIndex = 0;
      if (this.scrubberEl) {
        this.scrubberEl.min = '0';
        this.scrubberEl.max = String(Math.max(0, this.steps.length - 1));
        this.scrubberEl.value = '0';
      }
      this.renderStep(0);
    }

    setSpeed(multiplier) {
      this.speed = Math.max(0.25, Number(multiplier) || 1);
      if (this.playing) {
        this.pause();
        this.play();
      }
    }

    play() {
      if (this.steps.length <= 1) return;
      if (this.currentIndex >= this.steps.length - 1) {
        this.currentIndex = 0;
      }
      this.playing = true;
      this.updatePlayButton();
      const interval = Math.max(40, Math.round(this.baseIntervalMS / this.speed));
      this.timer = setInterval(() => {
        if (this.currentIndex < this.steps.length - 1) {
          this.currentIndex++;
          this.renderStep(this.currentIndex);
        } else {
          this.pause();
        }
      }, interval);
    }

    pause() {
      this.playing = false;
      if (this.timer) {
        clearInterval(this.timer);
        this.timer = null;
      }
      this.updatePlayButton();
    }

    togglePlay() {
      if (this.playing) {
        this.pause();
      } else {
        this.play();
      }
    }

    next() {
      this.pause();
      if (this.currentIndex < this.steps.length - 1) {
        this.currentIndex++;
        this.renderStep(this.currentIndex);
      }
    }

    prev() {
      this.pause();
      if (this.currentIndex > 0) {
        this.currentIndex--;
        this.renderStep(this.currentIndex);
      }
    }

    seek(idx) {
      this.pause();
      const clamped = Math.max(0, Math.min(this.steps.length - 1, Number(idx) || 0));
      this.currentIndex = clamped;
      this.renderStep(clamped);
    }

    replay() {
      this.seek(0);
      this.play();
    }

    updatePlayButton() {
      if (!this.playBtnEl) return;
      const t = global.CodingMerchant ? global.CodingMerchant.t : function (k, fb) { return fb; };
      this.playBtnEl.textContent = this.playing ? t('ws.pause', 'Pause') : t('ws.play', 'Play');
    }

    renderStep(idx) {
      if (!this.barsEl) return;
      if (this.steps.length === 0) {
        this.barsEl.innerHTML = '';
        if (this.stepCounterEl) this.stepCounterEl.textContent = '0 / 0';
        return;
      }

      const snap = this.steps[idx] || this.steps[0];
      const arr = Array.isArray(snap.array) ? snap.array : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const pivotIdx = typeof snap.pivot === 'number' ? snap.pivot : -1;

      const maxAbs = arr.reduce(function (m, v) { return Math.max(m, Math.abs(v)); }, 1);

      // Reuse or rebuild columns smoothly
      let cols = this.barsEl.children;
      if (cols.length !== arr.length) {
        this.barsEl.innerHTML = '';
        for (let i = 0; i < arr.length; i++) {
          const col = document.createElement('div');
          col.className = 'cm-bar-col';

          const valEl = document.createElement('div');
          valEl.className = 'cm-bar-val';

          const rectEl = document.createElement('div');
          rectEl.className = 'cm-bar-rect';

          const idxEl = document.createElement('div');
          idxEl.className = 'cm-bar-idx';
          idxEl.textContent = String(i);

          col.appendChild(valEl);
          col.appendChild(rectEl);
          col.appendChild(idxEl);
          this.barsEl.appendChild(col);
        }
        cols = this.barsEl.children;
      }

      for (let i = 0; i < arr.length; i++) {
        const col = cols[i];
        const val = arr[i];
        const pct = Math.max(8, Math.round((Math.abs(val) / maxAbs) * 145));

        col.className = 'cm-bar-col';
        if (sortedSet.has(i)) {
          col.classList.add('state-sorted');
        }
        if (i === pivotIdx) {
          col.classList.add('state-pivot');
        }
        if (activeSet.has(i)) {
          const typ = snap.type || 'compare';
          if (typ === 'swap' || typ === 'set') {
            col.classList.add('state-swap');
          } else if (typ === 'mark') {
            col.classList.add('state-mark');
          } else {
            col.classList.add('state-compare');
          }
        }

        col.children[0].textContent = String(val);
        col.children[1].style.height = pct + 'px';
        col.children[2].textContent = String(i);
      }

      if (this.scrubberEl) {
        this.scrubberEl.value = String(idx);
      }
      if (this.stepCounterEl) {
        this.stepCounterEl.textContent = (idx + 1) + ' / ' + this.steps.length + ' (' + (snap.type || 'step') + ')';
      }
      if (this.varsEl) {
        const vars = snap.vars || {};
        const entries = Object.keys(vars).map(function (k) { return k + '=' + JSON.stringify(vars[k]); });
        this.varsEl.textContent = entries.length > 0 ? entries.join(' · ') : '-';
      }
      if (this.logEl) {
        const lines = [];
        const start = Math.max(0, idx - 12);
        for (let k = start; k <= idx; k++) {
          const s = this.steps[k];
          const prefix = k === idx ? '▶ ' : '  ';
          lines.push(prefix + '[#' + (k + 1) + ' ' + s.type + '] ' + (s.message || JSON.stringify(s.array)));
        }
        this.logEl.textContent = lines.join('\n');
        this.logEl.scrollTop = this.logEl.scrollHeight;
      }
    }
  }

  global.CMVisualizer = AlgorithmVisualizer;
})(window);
