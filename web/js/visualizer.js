/**
 * Coding Merchant Native JS Multi-Mode Algorithm Visualization Engine
 */
(function (global) {
  'use strict';

  function esc(str) {
    return String(str == null ? '' : str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  function stateClass(idx, snap, activeSet, sortedSet, pivotIdx) {
    if (activeSet.has(idx)) {
      const typ = (snap && snap.type) || 'compare';
      if (typ === 'swap' || typ === 'set') return 'state-swap';
      if (typ === 'mark') return 'state-mark';
      return 'state-compare';
    }
    if (idx === pivotIdx) return 'state-pivot';
    if (sortedSet.has(idx)) return 'state-sorted';
    return '';
  }

  function buildPointerMap(vis) {
    const map = {};
    if (!vis || !Array.isArray(vis.pointers)) return map;
    for (let i = 0; i < vis.pointers.length; i++) {
      const p = vis.pointers[i];
      if (!p || typeof p.index !== 'number') continue;
      if (!map[p.index]) map[p.index] = [];
      map[p.index].push(p);
    }
    return map;
  }

  function renderPointerPillsHTML(ptrs) {
    if (!Array.isArray(ptrs) || ptrs.length === 0) {
      return '<div class="cm-ptr-row"></div>';
    }
    return '<div class="cm-ptr-row">' + ptrs.map(function (p) {
      const c = p.color ? (' ptr-' + esc(p.color)) : '';
      return '<span class="cm-ptr-pill' + c + '">' + esc(p.label) + '</span>';
    }).join('') + '</div>';
  }

  function renderTopBarHTML(vis, fallbackTitle) {
    const badge = (vis && vis.badge) || fallbackTitle || '';
    const hasRange = vis && Array.isArray(vis.range) && vis.range.length === 2;
    const hasBest = vis && Array.isArray(vis.best_range) && vis.best_range.length === 2;
    if (!badge && !hasRange && !hasBest) return '';
    let html = '<div class="cm-stage-top-bar">';
    html += badge ? ('<span class="cm-stage-badge">' + esc(badge) + '</span>') : '<span></span>';
    const pills = [];
    if (hasRange) {
      pills.push('<span class="cm-stage-subpill">range [' + vis.range[0] + '..' + vis.range[1] + ']</span>');
    }
    if (hasBest) {
      pills.push('<span class="cm-stage-subpill" style="border-color:rgba(52,168,83,0.4);color:var(--cm-success,#1e8e3e);">best [' + vis.best_range[0] + '..' + vis.best_range[1] + ']</span>');
    }
    if (pills.length > 0) {
      html += '<div style="display:flex;gap:6px;flex-wrap:wrap;">' + pills.join('') + '</div>';
    }
    html += '</div>';
    return html;
  }

  function buildInitialHeapTree(arr) {
    if (!Array.isArray(arr) || arr.length === 0) return null;
    const nodes = [];
    for (let i = 0; i < arr.length; i++) {
      nodes.push({
        id: i,
        parent: i === 0 ? -1 : Math.floor((i - 1) / 2),
        side: i === 0 ? '' : (i % 2 === 1 ? 'L' : 'R'),
        label: String(arr[i]),
        value: '[' + i + ']',
        state: 'pending',
        depth: Math.floor(Math.log2(i + 1))
      });
    }
    return {
      root_label: 'heap(' + arr.length + '/' + arr.length + ')',
      active_id: -1,
      nodes: nodes
    };
  }

  class AlgorithmVisualizer {
    constructor(opts) {
      this.barsEl = opts.barsEl;
      this.legendEl = opts.legendEl || null;
      this.stepCounterEl = opts.stepCounterEl;
      this.varsEl = opts.varsEl;
      this.logEl = opts.logEl;
      this.scrubberEl = opts.scrubberEl;
      this.playBtnEl = opts.playBtnEl;
      this.onStepChange = typeof opts.onStepChange === 'function' ? opts.onStepChange : null;

      this.steps = [];
      this.currentIndex = 0;
      this.timer = null;
      this.speed = 1;
      this.playing = false;
      this.baseIntervalMS = 450;
      this.visualMode = 'bars';
      this.treeLayout = null;
    }

    setVisualMode(mode) {
      this.visualMode = mode || 'bars';
      this.updateLegend();
    }

    updateLegend() {
      if (!this.legendEl) return;
      const t = global.CodingMerchant ? global.CodingMerchant.t : function (k, fb) { return fb; };
      const dot = function (colorVar, label) {
        return '<span class="cm-legend-item"><span class="cm-dot" style="background:var(' + colorVar + ');"></span><span>' + label + '</span></span>';
      };

      switch (this.visualMode) {
        case 'tree':
          this.legendEl.innerHTML =
            dot('--cm-bar-default', t('ws.tree_pending', '等待返回')) +
            dot('--cm-bar-compare', t('ws.tree_active', '当前调用')) +
            dot('--cm-bar-pivot', t('ws.tree_branch', '递归展开')) +
            dot('--cm-bar-sorted', t('ws.tree_done', '基准 / 已返回'));
          break;
        case 'heap':
          this.legendEl.innerHTML =
            dot('--cm-bar-default', '堆内元素') +
            dot('--cm-bar-compare', '比较子节点') +
            dot('--cm-bar-swap', '交换/提取堆顶') +
            dot('--cm-bar-sorted', '已排序后缀');
          break;
        case 'line_chart':
          this.legendEl.innerHTML =
            dot('--cm-bar-default', '价格走势') +
            dot('--cm-bar-pivot', '最低买入点') +
            dot('--cm-bar-compare', '当前卖出考察') +
            dot('--cm-bar-sorted', '最优买卖区间');
          break;
        case 'jump_track':
          this.legendEl.innerHTML =
            dot('--cm-bar-default', '未覆盖') +
            dot('--cm-bar-compare', '当前起跳') +
            dot('--cm-bar-pivot', '最远可达边界') +
            dot('--cm-bar-sorted', '已确认可达');
          break;
        case 'sieve_grid':
          this.legendEl.innerHTML =
            dot('--cm-bar-default', '待筛候选') +
            dot('--cm-bar-pivot', '当前基准质数') +
            dot('--cm-bar-swap', '标记划除合数') +
            dot('--cm-bar-sorted', '确认质数');
          break;
        case 'stack':
          this.legendEl.innerHTML =
            dot('--cm-bar-default', '未入栈/待定') +
            dot('--cm-bar-pivot', '栈内待匹配') +
            dot('--cm-bar-compare', '弹栈比较') +
            dot('--cm-bar-swap', '写入答案') +
            dot('--cm-bar-sorted', '已解决');
          break;
        case 'dp_stairs':
        case 'dp_cards':
        case 'dp_coins':
          this.legendEl.innerHTML =
            dot('--cm-bar-default', '初始/未更新') +
            dot('--cm-bar-compare', '状态转移来源') +
            dot('--cm-bar-swap', '更新当前DP') +
            dot('--cm-bar-pivot', '目标位置') +
            dot('--cm-bar-sorted', '状态已收敛');
          break;
        default:
          this.legendEl.innerHTML =
            dot('--cm-bar-default', t('ws.legend_default', '未排序')) +
            dot('--cm-bar-compare', t('ws.legend_compare', '比较中')) +
            dot('--cm-bar-swap', t('ws.legend_swap', '交换/写入')) +
            dot('--cm-bar-pivot', t('ws.legend_pivot', '基准/标记')) +
            dot('--cm-bar-sorted', t('ws.legend_sorted', '已就位'));
          break;
      }
    }

    computeTreeLayout(tree) {
      if (!tree || !Array.isArray(tree.nodes) || tree.nodes.length === 0) return null;
      const nodes = tree.nodes;
      const byId = {};
      const children = {};
      let root = nodes[0];
      for (let i = 0; i < nodes.length; i++) {
        byId[nodes[i].id] = nodes[i];
        children[nodes[i].id] = [];
        if (nodes[i].parent === -1) root = nodes[i];
      }
      for (let i = 0; i < nodes.length; i++) {
        const nd = nodes[i];
        if (nd.parent !== -1 && children[nd.parent]) {
          children[nd.parent].push(nd.id);
        }
      }
      Object.keys(children).forEach(function (pid) {
        children[pid].sort(function (a, b) {
          const sa = (byId[a] && byId[a].side) || '';
          const sb = (byId[b] && byId[b].side) || '';
          if (sa === 'L' && sb === 'R') return -1;
          if (sa === 'R' && sb === 'L') return 1;
          return a - b;
        });
      });

      let nextSlot = 0;
      let maxDepth = 0;
      const rawX = {};
      function assign(id) {
        const node = byId[id];
        if (!node) return 0;
        if (node.depth > maxDepth) maxDepth = node.depth;
        const kids = children[id] || [];
        if (kids.length === 0) {
          rawX[id] = nextSlot++;
          return rawX[id];
        }
        if (kids.length === 1) {
          rawX[id] = assign(kids[0]);
          return rawX[id];
        }
        const lx = assign(kids[0]);
        const rx = assign(kids[1]);
        rawX[id] = (lx + rx) / 2;
        return rawX[id];
      }
      assign(root.id);

      const leafCount = Math.max(1, nextSlot);
      const stepX = Math.max(60, Math.min(92, Math.floor(680 / leafCount)));
      const padX = 46;
      const padY = 28;
      const width = Math.max(520, (leafCount - 1) * stepX + padX * 2);
      const levelGap = maxDepth >= 5 ? 46 : (maxDepth >= 4 ? 52 : 62);
      const height = Math.max(225, padY * 2 + maxDepth * levelGap + 18);

      const pos = {};
      for (let i = 0; i < nodes.length; i++) {
        const nd = nodes[i];
        const rx = typeof rawX[nd.id] === 'number' ? rawX[nd.id] : 0;
        const x = leafCount === 1 ? width / 2 : (padX + rx * stepX);
        const y = padY + nd.depth * levelGap;
        pos[nd.id] = { x: x, y: y };
      }
      return { pos: pos, width: width, height: height };
    }

    load(steps, initialArray) {
      this.pause();
      const inputArr = Array.isArray(initialArray) ? initialArray.slice() : [];
      if (Array.isArray(steps) && steps.length > 0) {
        this.steps = steps;
      } else if (inputArr.length > 0) {
        if (this.visualMode === 'tree') {
          const nVal = Math.max(0, Math.min(6, Number(inputArr[0]) || 0));
          this.steps = [{
            step: 0,
            type: 'init',
            array: [nVal],
            active: [],
            sorted: [],
            pivot: -1,
            vars: { n: nVal },
            tree: {
              root_label: 'fib(' + nVal + ')',
              active_id: 0,
              nodes: [{ id: 0, parent: -1, side: '', label: 'fib(' + nVal + ')', value: '', state: 'active', depth: 0 }]
            },
            message: 'Ready'
          }];
        } else if (this.visualMode === 'heap') {
          this.steps = [{
            step: 0,
            type: 'init',
            array: inputArr,
            active: [],
            sorted: [],
            pivot: -1,
            vars: { n: inputArr.length },
            tree: buildInitialHeapTree(inputArr),
            visual: { mode: 'heap', badge: 'Max-Heap (' + inputArr.length + ' nodes)' },
            message: 'Ready'
          }];
        } else if (this.visualMode === 'dp_coins') {
          const amt = 11;
          const dpInit = [0];
          for (let i = 1; i <= amt; i++) dpInit.push(99);
          this.steps = [{
            step: 0,
            type: 'init',
            array: dpInit,
            active: [0],
            sorted: [0],
            pivot: 0,
            vars: { amount: amt, coins: inputArr },
            visual: { mode: 'dp_coins', aux_label: 'coins', aux_array: inputArr, badge: 'target = ' + amt },
            message: 'Ready'
          }];
        } else if (this.visualMode === 'stack') {
          this.steps = [{
            step: 0,
            type: 'init',
            array: inputArr.map(function () { return -1; }),
            active: [],
            sorted: [],
            pivot: -1,
            vars: { n: inputArr.length },
            visual: { mode: 'stack', aux_label: 'nums', aux_array: inputArr, badge: 'Monotonic Stack' },
            message: 'Ready'
          }];
        } else if (this.visualMode === 'dp_cards' || this.visualMode === 'gcd_flow') {
          this.steps = [{
            step: 0,
            type: 'init',
            array: inputArr,
            active: [],
            sorted: [],
            pivot: -1,
            vars: { n: inputArr.length },
            visual: { mode: this.visualMode, aux_label: this.visualMode === 'dp_cards' ? 'nums' : 'orig', aux_array: inputArr, badge: 'Ready' },
            message: 'Ready'
          }];
        } else if (this.visualMode === 'signed_bars') {
          this.steps = [{
            step: 0,
            type: 'init',
            array: inputArr,
            active: [],
            sorted: [],
            pivot: -1,
            vars: { n: inputArr.length },
            visual: { mode: 'bars', signed: true, badge: 'Ready' },
            message: 'Ready'
          }];
        } else {
          this.steps = [{
            step: 0,
            type: 'init',
            array: inputArr,
            active: [],
            sorted: [],
            pivot: -1,
            vars: { n: inputArr.length },
            visual: { mode: this.visualMode || 'bars' },
            message: 'Ready'
          }];
        }
      } else {
        this.steps = [];
      }

      let fullTree = null;
      let detectedMode = '';
      for (let i = this.steps.length - 1; i >= 0; i--) {
        const s = this.steps[i];
        if (!s) continue;
        if (!detectedMode && s.visual && s.visual.mode) {
          detectedMode = s.visual.mode;
        }
        if (!fullTree && s.tree && Array.isArray(s.tree.nodes) && s.tree.nodes.length > 0) {
          fullTree = s.tree;
        }
        if (fullTree && detectedMode) break;
      }

      if (detectedMode) {
        this.setVisualMode(detectedMode);
      } else if (fullTree) {
        this.setVisualMode('tree');
      } else if (!this.visualMode) {
        this.setVisualMode('bars');
      }

      if (fullTree) {
        this.treeLayout = this.computeTreeLayout(fullTree);
      } else {
        this.treeLayout = null;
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

    renderTreeStep(snap) {
      const tree = snap.tree;
      const layout = this.treeLayout || this.computeTreeLayout(tree);
      if (!layout) return;

      const vis = snap.visual || {};
      const isHeap = vis.mode === 'heap';
      this.barsEl.className = isHeap ? 'cm-bars cm-vis-host' : 'cm-bars cm-tree-mode';

      const pos = layout.pos;
      const activeId = typeof tree.active_id === 'number' ? tree.active_id : -1;
      const isBranching = snap.type === 'mark';
      const svgParts = [
        '<svg class="cm-tree-svg" viewBox="0 0 ' + layout.width + ' ' + layout.height + '" preserveAspectRatio="xMidYMid meet">'
      ];

      for (let i = 0; i < tree.nodes.length; i++) {
        const nd = tree.nodes[i];
        if (nd.parent === -1 || !pos[nd.parent] || !pos[nd.id]) continue;
        const p1 = pos[nd.parent];
        const p2 = pos[nd.id];
        const y1 = p1.y + 16;
        const y2 = p2.y - 16;
        const midY = (y1 + y2) / 2;
        let edgeCls = 'cm-tree-edge';
        if (nd.id === activeId || nd.parent === activeId) {
          edgeCls += ' is-active';
        } else if (nd.state === 'base' || nd.state === 'done') {
          edgeCls += ' is-done';
        }
        svgParts.push(
          '<path class="' + edgeCls + '" d="M ' + p1.x + ',' + y1 + ' C ' + p1.x + ',' + midY + ' ' + p2.x + ',' + midY + ' ' + p2.x + ',' + y2 + '"/>'
        );
        const mx = (p1.x + p2.x) / 2 + (nd.side === 'L' ? -9 : 9);
        const my = (y1 + y2) / 2 - 2;
        const edgeText = isHeap ? (nd.side || '') : (nd.side === 'L' ? 'n-1' : 'n-2');
        if (edgeText) {
          svgParts.push('<text class="cm-tree-edge-lbl" x="' + mx + '" y="' + my + '">' + esc(edgeText) + '</text>');
        }
      }

      for (let i = 0; i < tree.nodes.length; i++) {
        const nd = tree.nodes[i];
        const p = pos[nd.id];
        if (!p) continue;
        const isAct = nd.id === activeId;
        let cls = 'cm-tree-node state-' + (nd.state || 'pending');
        if (isAct && isBranching) cls += ' is-branching';
        const w = isHeap ? 50 : 54;
        const h = nd.value !== '' ? 36 : 28;
        const x = p.x - w / 2;
        const y = p.y - h / 2;

        svgParts.push('<g class="' + cls + '">');
        if (isAct) {
          svgParts.push('<rect class="cm-tree-ring" x="' + (x - 4) + '" y="' + (y - 4) + '" width="' + (w + 8) + '" height="' + (h + 8) + '" rx="12"/>');
        }
        svgParts.push('<rect x="' + x + '" y="' + y + '" width="' + w + '" height="' + h + '" rx="9"/>');
        if (nd.value !== '') {
          const valPrefix = isHeap ? '' : '= ';
          svgParts.push('<text class="cm-tree-lbl" x="' + p.x + '" y="' + (p.y - 2) + '">' + esc(nd.label) + '</text>');
          svgParts.push('<text class="cm-tree-val" x="' + p.x + '" y="' + (p.y + 12) + '">' + esc(valPrefix + nd.value) + '</text>');
        } else {
          svgParts.push('<text class="cm-tree-lbl" x="' + p.x + '" y="' + (p.y + 4) + '">' + esc(nd.label) + '</text>');
        }
        svgParts.push('</g>');
      }
      svgParts.push('</svg>');

      if (!isHeap) {
        this.barsEl.innerHTML = svgParts.join('');
        return;
      }

      const arr = Array.isArray(snap.array) ? snap.array : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const pivotIdx = typeof snap.pivot === 'number' ? snap.pivot : -1;
      const ptrMap = buildPointerMap(vis);

      let html = renderTopBarHTML(vis, 'Binary Max-Heap');
      html += '<div class="cm-vis-svg-wrap">' + svgParts.join('') + '</div>';
      html += '<div class="cm-heap-array-strip">';
      for (let i = 0; i < arr.length; i++) {
        const cls = stateClass(i, snap, activeSet, sortedSet, pivotIdx);
        html += '<div class="cm-heap-cell ' + cls + '">';
        html += '<div class="cm-heap-cell-val">' + esc(arr[i]) + '</div>';
        html += '<div class="cm-heap-cell-idx">[' + i + ']</div>';
        html += renderPointerPillsHTML(ptrMap[i]);
        html += '</div>';
      }
      html += '</div>';
      this.barsEl.innerHTML = html;
    }

    renderBarsStep(snap) {
      const vis = snap.visual || {};
      const arr = Array.isArray(snap.array) ? snap.array : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const pivotIdx = typeof snap.pivot === 'number' ? snap.pivot : -1;
      const ptrMap = buildPointerMap(vis);
      const hasRange = Array.isArray(vis.range) && vis.range.length === 2;
      const hasBest = Array.isArray(vis.best_range) && vis.best_range.length === 2;
      const isSigned = Boolean(vis.signed) || arr.some(function (v) { return v < 0; });

      this.barsEl.className = 'cm-bars cm-vis-host';
      let html = renderTopBarHTML(vis, '');

      if (Array.isArray(vis.aux_array) && vis.aux_array.length > 0) {
        html += '<div class="cm-aux-strip"><span class="cm-aux-lbl">' + esc(vis.aux_label || 'orig') + ':</span>';
        for (let i = 0; i < vis.aux_array.length; i++) {
          html += '<span class="cm-aux-chip">[' + i + ']=' + esc(vis.aux_array[i]) + '</span>';
        }
        html += '</div>';
      }

      const maxAbs = arr.reduce(function (m, v) { return Math.max(m, Math.abs(v)); }, 1);
      html += '<div class="cm-bars-row' + (isSigned ? ' cm-signed-bars' : '') + '">';
      for (let i = 0; i < arr.length; i++) {
        const val = arr[i];
        const stCls = stateClass(i, snap, activeSet, sortedSet, pivotIdx);
        const inRange = hasRange && i >= vis.range[0] && i <= vis.range[1];
        const inBest = hasBest && i >= vis.best_range[0] && i <= vis.best_range[1];
        let colCls = isSigned ? 'cm-signed-col' : 'cm-bar-col';
        if (stCls) colCls += ' ' + stCls;
        if (inRange) colCls += ' in-range';
        if (inBest) colCls += ' in-best-range';

        if (isSigned) {
          const barH = val === 0 ? 4 : Math.max(8, Math.round((Math.abs(val) / maxAbs) * 52));
          html += '<div class="' + colCls + '">';
          html += '<div class="cm-signed-halves">';
          html += '<div class="cm-signed-pos">';
          if (val >= 0) {
            html += '<div class="cm-bar-val">' + esc(val) + '</div>';
            html += '<div class="cm-bar-rect" style="height:' + barH + 'px;"></div>';
          }
          html += '</div>';
          html += '<div class="cm-signed-neg">';
          if (val < 0) {
            html += '<div class="cm-bar-rect" style="height:' + barH + 'px;"></div>';
            html += '<div class="cm-bar-val">' + esc(val) + '</div>';
          }
          html += '</div>';
          html += '</div>';
          html += '<div class="cm-bar-idx">' + i + '</div>';
          html += renderPointerPillsHTML(ptrMap[i]);
          html += '</div>';
        } else {
          const pct = Math.max(10, Math.round((Math.abs(val) / maxAbs) * 138));
          html += '<div class="' + colCls + '">';
          html += '<div class="cm-bar-val">' + esc(val) + '</div>';
          html += '<div class="cm-bar-rect" style="height:' + pct + 'px;"></div>';
          html += '<div class="cm-bar-idx">' + i + '</div>';
          html += renderPointerPillsHTML(ptrMap[i]);
          html += '</div>';
        }
      }
      html += '</div>';

      if (Array.isArray(vis.buckets) && vis.buckets.length > 0) {
        html += '<div class="cm-buckets-strip">';
        for (let b = 0; b < vis.buckets.length; b++) {
          const bk = vis.buckets[b];
          html += '<div class="cm-bucket-box' + (bk.active ? ' is-active' : '') + '">';
          html += '<div class="cm-bucket-head">[' + esc(bk.label) + ']</div>';
          if (Array.isArray(bk.values) && bk.values.length > 0) {
            html += '<div class="cm-bucket-vals">';
            for (let k = 0; k < bk.values.length; k++) {
              html += '<span class="cm-bucket-val">' + esc(bk.values[k]) + '</span>';
            }
            html += '</div>';
          } else {
            html += '<div class="cm-bucket-cnt">×' + esc(bk.count || 0) + '</div>';
          }
          html += '</div>';
        }
        html += '</div>';
      }

      this.barsEl.innerHTML = html;
    }

    renderLineChartStep(snap) {
      const vis = snap.visual || {};
      const arr = Array.isArray(snap.array) ? snap.array : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const ptrMap = buildPointerMap(vis);

      this.barsEl.className = 'cm-bars cm-vis-host';
      let html = renderTopBarHTML(vis, 'Stock Price Trend');

      const n = arr.length;
      if (n === 0) {
        this.barsEl.innerHTML = html;
        return;
      }

      const w = 620;
      const h = 205;
      const padL = 44;
      const padR = 32;
      const padT = 28;
      const padB = 40;
      const plotW = w - padL - padR;
      const plotH = h - padT - padB;
      const minV = arr.reduce(function (m, v) { return Math.min(m, v); }, arr[0]);
      const maxV = arr.reduce(function (m, v) { return Math.max(m, v); }, arr[0]);
      const span = Math.max(1, maxV - minV);

      const pts = [];
      for (let i = 0; i < n; i++) {
        const x = n === 1 ? (padL + plotW / 2) : (padL + (i / (n - 1)) * plotW);
        const y = padT + plotH - ((arr[i] - minV) / span) * (plotH - 16) - 8;
        pts.push({ x: Math.round(x * 10) / 10, y: Math.round(y * 10) / 10, v: arr[i] });
      }

      const svg = ['<svg class="cm-vis-svg" viewBox="0 0 ' + w + ' ' + h + '" preserveAspectRatio="xMidYMid meet">'];
      svg.push('<defs><linearGradient id="cmLineArea" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color="var(--cm-bar-default,#4285f4)" stop-opacity="0.24"/><stop offset="100%" stop-color="var(--cm-bar-default,#4285f4)" stop-opacity="0.02"/></linearGradient></defs>');

      // Grid lines
      [0, 0.5, 1].forEach(function (frac) {
        const gy = Math.round(padT + (1 - frac) * plotH);
        const gv = Math.round(minV + frac * span);
        svg.push('<line class="cm-svg-grid" x1="' + padL + '" y1="' + gy + '" x2="' + (w - padR) + '" y2="' + gy + '"/>');
        svg.push('<text class="cm-svg-sub" x="' + (padL - 18) + '" y="' + (gy + 3) + '">' + gv + '</text>');
      });

      // Best buy->sell band
      if (Array.isArray(vis.best_range) && vis.best_range.length === 2) {
        const b = vis.best_range[0];
        const s = vis.best_range[1];
        if (b >= 0 && s > b && s < n) {
          const pB = pts[b];
          const pS = pts[s];
          svg.push('<rect x="' + pB.x + '" y="' + padT + '" width="' + (pS.x - pB.x) + '" height="' + plotH + '" fill="var(--cm-bar-sorted,#34a853)" opacity="0.09" rx="6"/>');
          svg.push('<line x1="' + pB.x + '" y1="' + pB.y + '" x2="' + pS.x + '" y2="' + pS.y + '" stroke="var(--cm-bar-sorted,#34a853)" stroke-width="2" stroke-dasharray="5 4"/>');
        }
      }

      const polyCoords = pts.map(function (p) { return p.x + ',' + p.y; }).join(' ');
      const areaCoords = pts[0].x + ',' + (padT + plotH) + ' ' + polyCoords + ' ' + pts[pts.length - 1].x + ',' + (padT + plotH);
      svg.push('<polygon points="' + areaCoords + '" fill="url(#cmLineArea)"/>');
      svg.push('<polyline fill="none" stroke="var(--cm-bar-default,#4285f4)" stroke-width="2.8" stroke-linejoin="round" stroke-linecap="round" points="' + polyCoords + '"/>');

      for (let i = 0; i < n; i++) {
        const p = pts[i];
        let fill = 'var(--cm-bar-default,#4285f4)';
        let r = 5.5;
        if (sortedSet.has(i)) {
          fill = 'var(--cm-bar-sorted,#34a853)';
          r = 7;
        } else if (activeSet.has(i)) {
          fill = snap.type === 'mark' ? 'var(--cm-bar-pivot,#9334e6)' : 'var(--cm-bar-compare,#f9ab00)';
          r = 7;
        } else if (i === snap.pivot) {
          fill = 'var(--cm-bar-pivot,#9334e6)';
          r = 6.5;
        }
        svg.push('<circle cx="' + p.x + '" cy="' + p.y + '" r="' + r + '" fill="' + fill + '" stroke="var(--cm-bg-surface,#fff)" stroke-width="2"/>');
        svg.push('<text class="cm-svg-lbl" x="' + p.x + '" y="' + (p.y - 12) + '">' + esc(p.v) + '</text>');
        svg.push('<text class="cm-svg-sub" x="' + p.x + '" y="' + (h - 22) + '">d' + i + '</text>');

        const pTags = ptrMap[i];
        if (Array.isArray(pTags) && pTags.length > 0) {
          const tagTxt = pTags.map(function (t) { return t.label; }).join('/');
          const tagFill = pTags[0].color === 'sorted' ? 'var(--cm-bar-sorted,#34a853)'
            : (pTags[0].color === 'compare' ? 'var(--cm-bar-compare,#f9ab00)' : 'var(--cm-bar-pivot,#9334e6)');
          svg.push('<rect x="' + (p.x - 21) + '" y="' + (h - 17) + '" width="42" height="14" rx="4" fill="' + tagFill + '"/>');
          svg.push('<text x="' + p.x + '" y="' + (h - 7) + '" font-family="var(--cm-font-mono,monospace)" font-size="9.5" font-weight="700" fill="#fff" text-anchor="middle">' + esc(tagTxt) + '</text>');
        }
      }
      svg.push('</svg>');

      html += '<div class="cm-vis-svg-wrap">' + svg.join('') + '</div>';
      this.barsEl.innerHTML = html;
    }

    renderJumpTrackStep(snap) {
      const vis = snap.visual || {};
      const arr = Array.isArray(snap.array) ? snap.array : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const ptrMap = buildPointerMap(vis);
      const farthest = typeof snap.pivot === 'number' && snap.pivot >= 0 ? snap.pivot : 0;

      this.barsEl.className = 'cm-bars cm-vis-host';
      let html = renderTopBarHTML(vis, 'Jump Reachability');
      const n = arr.length;
      if (n === 0) {
        this.barsEl.innerHTML = html;
        return;
      }

      const w = 620;
      const h = 198;
      const padX = 34;
      const boxW = Math.min(58, Math.max(38, Math.floor((w - padX * 2) / n) - 8));
      const stepX = (w - padX * 2) / n;
      const cellY = 112;
      const cellH = 44;

      const centerOf = function (idx) {
        return Math.round((padX + idx * stepX + stepX / 2) * 10) / 10;
      };

      const svg = ['<svg class="cm-vis-svg" viewBox="0 0 ' + w + ' ' + h + '" preserveAspectRatio="xMidYMid meet">'];
      svg.push('<defs><marker id="cmJumpArrow" viewBox="0 0 10 10" refX="7" refY="5" markerWidth="6" markerHeight="6" orient="auto"><path d="M 0 1 L 8 5 L 0 9 z" fill="var(--cm-bar-pivot,#9334e6)"/></marker></defs>');

      // Shaded reachable zone [0..farthest]
      if (farthest < n) {
        const rxEnd = centerOf(farthest) + boxW / 2 + 4;
        svg.push('<rect x="' + (centerOf(0) - boxW / 2 - 4) + '" y="' + (cellY - 8) + '" width="' + Math.max(10, rxEnd - (centerOf(0) - boxW / 2 - 4)) + '" height="' + (cellH + 16) + '" rx="8" fill="var(--cm-bar-sorted,#34a853)" opacity="0.08"/>');
        svg.push('<line x1="' + rxEnd + '" y1="22" x2="' + rxEnd + '" y2="' + (cellY + cellH + 12) + '" stroke="var(--cm-bar-pivot,#9334e6)" stroke-width="1.8" stroke-dasharray="4 3"/>');
      }

      // Draw active jump arc
      if (Array.isArray(vis.range) && vis.range.length === 2) {
        const from = vis.range[0];
        const to = Math.min(n - 1, Math.max(from, vis.range[1]));
        if (from >= 0 && from < n && to > from) {
          const x1 = centerOf(from);
          const x2 = centerOf(to);
          const arcH = Math.min(82, 26 + (to - from) * 12);
          const midX = (x1 + x2) / 2;
          const ctrlY = cellY - arcH;
          svg.push('<path d="M ' + x1 + ',' + (cellY - 4) + ' Q ' + midX + ',' + ctrlY + ' ' + x2 + ',' + (cellY - 8) + '" fill="none" stroke="var(--cm-bar-pivot,#9334e6)" stroke-width="2.6" marker-end="url(#cmJumpArrow)"/>');
          svg.push('<text class="cm-svg-lbl" x="' + midX + '" y="' + Math.max(16, ctrlY + 14) + '" fill="var(--cm-bar-pivot,#9334e6)">+' + esc(arr[from]) + '</text>');
        }
      }

      for (let i = 0; i < n; i++) {
        const cx = centerOf(i);
        const bx = cx - boxW / 2;
        let fill = 'var(--cm-bg-elevated,#f8f9fa)';
        let stroke = 'var(--cm-border,#dadce0)';
        if (sortedSet.has(i)) {
          fill = 'var(--cm-success-subtle,#e6f4ea)';
          stroke = 'var(--cm-bar-sorted,#34a853)';
        }
        if (activeSet.has(i)) {
          fill = snap.type === 'mark' ? 'var(--cm-purple-subtle,#f3e8fd)' : 'var(--cm-warning-subtle,#fef7e0)';
          stroke = snap.type === 'mark' ? 'var(--cm-bar-pivot,#9334e6)' : 'var(--cm-bar-compare,#f9ab00)';
        }
        svg.push('<rect x="' + bx + '" y="' + cellY + '" width="' + boxW + '" height="' + cellH + '" rx="8" fill="' + fill + '" stroke="' + stroke + '" stroke-width="2"/>');
        svg.push('<text class="cm-svg-lbl" x="' + cx + '" y="' + (cellY + 21) + '">' + esc(arr[i]) + '</text>');
        svg.push('<text class="cm-svg-sub" x="' + cx + '" y="' + (cellY + 37) + '">[' + i + ']</text>');

        const pTags = ptrMap[i];
        if (Array.isArray(pTags) && pTags.length > 0) {
          const lbl = pTags.map(function (p) { return p.label; }).join(',');
          const col = pTags[0].color === 'swap' ? 'var(--cm-bar-swap,#ea4335)'
            : (pTags[0].color === 'sorted' ? 'var(--cm-bar-sorted,#34a853)'
              : (pTags[0].color === 'compare' ? 'var(--cm-bar-compare,#f9ab00)' : 'var(--cm-bar-pivot,#9334e6)'));
          svg.push('<rect x="' + (cx - 22) + '" y="' + (cellY + cellH + 8) + '" width="44" height="15" rx="4" fill="' + col + '"/>');
          svg.push('<text x="' + cx + '" y="' + (cellY + cellH + 19) + '" font-family="var(--cm-font-mono,monospace)" font-size="9.5" font-weight="700" fill="#fff" text-anchor="middle">' + esc(lbl) + '</text>');
        }
      }

      svg.push('</svg>');
      html += '<div class="cm-vis-svg-wrap">' + svg.join('') + '</div>';
      this.barsEl.innerHTML = html;
    }

    renderDpStairsStep(snap) {
      const vis = snap.visual || {};
      const arr = Array.isArray(snap.array) ? snap.array : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const pivotIdx = typeof snap.pivot === 'number' ? snap.pivot : -1;

      this.barsEl.className = 'cm-bars cm-vis-host';
      let html = renderTopBarHTML(vis, 'Climbing Stairs DP');
      const n = arr.length;
      if (n === 0) {
        this.barsEl.innerHTML = html;
        return;
      }

      const w = 620;
      const h = 210;
      const padL = 24;
      const padR = 24;
      const baseBottom = 184;
      const stepW = (w - padL - padR) / n;
      const rise = Math.min(18, Math.floor(110 / Math.max(1, n)));
      const boxH = 30;

      const svg = ['<svg class="cm-vis-svg" viewBox="0 0 ' + w + ' ' + h + '" preserveAspectRatio="xMidYMid meet">'];
      svg.push('<defs><marker id="cmStairArr" viewBox="0 0 10 10" refX="7" refY="5" markerWidth="5" markerHeight="5" orient="auto"><path d="M 0 1 L 8 5 L 0 9 z" fill="var(--cm-bar-pivot,#9334e6)"/></marker></defs>');

      const tops = [];
      for (let i = 0; i < n; i++) {
        const x = padL + i * stepW + 3;
        const bw = Math.max(24, stepW - 6);
        const y = baseBottom - (i + 1) * rise - 10;
        tops.push({ x: x + bw / 2, y: y });

        let fill = 'var(--cm-bg-elevated,#f8f9fa)';
        let stroke = 'var(--cm-border,#dadce0)';
        if (sortedSet.has(i)) {
          fill = 'var(--cm-success-subtle,#e6f4ea)';
          stroke = 'var(--cm-bar-sorted,#34a853)';
        }
        if (i === pivotIdx) {
          fill = 'var(--cm-purple-subtle,#f3e8fd)';
          stroke = 'var(--cm-bar-pivot,#9334e6)';
        }
        if (activeSet.has(i)) {
          fill = (snap.type === 'set' || snap.type === 'swap') ? 'var(--cm-danger-subtle,#fce8e6)' : 'var(--cm-warning-subtle,#fef7e0)';
          stroke = (snap.type === 'set' || snap.type === 'swap') ? 'var(--cm-bar-swap,#ea4335)' : 'var(--cm-bar-compare,#f9ab00)';
        }

        svg.push('<rect x="' + x + '" y="' + y + '" width="' + bw + '" height="' + boxH + '" rx="6" fill="' + fill + '" stroke="' + stroke + '" stroke-width="2"/>');
        svg.push('<text class="cm-svg-lbl" x="' + (x + bw / 2) + '" y="' + (y + 19) + '">' + esc(arr[i]) + '</text>');
        svg.push('<text class="cm-svg-sub" x="' + (x + bw / 2) + '" y="' + (y + boxH + 13) + '">#' + i + '</text>');
      }

      if (pivotIdx >= 2 && pivotIdx < n && (snap.type === 'compare' || snap.type === 'set')) {
        const target = tops[pivotIdx];
        [pivotIdx - 1, pivotIdx - 2].forEach(function (srcIdx, idxOff) {
          const src = tops[srcIdx];
          const midX = (src.x + target.x) / 2;
          const arcY = Math.min(src.y, target.y) - (idxOff === 0 ? 22 : 42);
          svg.push('<path d="M ' + src.x + ',' + (src.y - 2) + ' Q ' + midX + ',' + arcY + ' ' + (target.x - (idxOff === 0 ? 4 : 10)) + ',' + (target.y - 3) + '" fill="none" stroke="var(--cm-bar-pivot,#9334e6)" stroke-width="2" marker-end="url(#cmStairArr)"/>');
          svg.push('<text class="cm-svg-sub" x="' + midX + '" y="' + (arcY + 10) + '" fill="var(--cm-bar-pivot,#9334e6)">' + (idxOff === 0 ? '+1' : '+2') + '</text>');
        });
      }

      svg.push('</svg>');
      html += '<div class="cm-vis-svg-wrap">' + svg.join('') + '</div>';
      this.barsEl.innerHTML = html;
    }

    renderDpCardsStep(snap) {
      const vis = snap.visual || {};
      const dpArr = Array.isArray(snap.array) ? snap.array : [];
      const auxArr = Array.isArray(vis.aux_array) ? vis.aux_array : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const pivotIdx = typeof snap.pivot === 'number' ? snap.pivot : -1;
      const ptrMap = buildPointerMap(vis);

      this.barsEl.className = 'cm-bars cm-vis-host';
      let html = renderTopBarHTML(vis, 'DP State Table');
      html += '<div class="cm-dp-cards-wrap">';

      if (auxArr.length > 0) {
        html += '<div class="cm-dp-row-box"><div class="cm-dp-row-label">' + esc(vis.aux_label || 'nums') + '</div><div class="cm-dp-row-cells">';
        for (let i = 0; i < auxArr.length; i++) {
          const cls = (i === pivotIdx) ? 'state-pivot' : (activeSet.has(i) ? 'state-compare' : '');
          html += '<div class="cm-dp-card ' + cls + '"><div class="cm-dp-card-val">' + esc(auxArr[i]) + '</div><div class="cm-dp-card-idx">[' + i + ']</div></div>';
        }
        html += '</div></div>';
      }

      html += '<div class="cm-dp-row-box"><div class="cm-dp-row-label">dp</div><div class="cm-dp-row-cells">';
      for (let i = 0; i < dpArr.length; i++) {
        const cls = stateClass(i, snap, activeSet, sortedSet, pivotIdx);
        html += '<div class="cm-dp-card ' + cls + '">';
        html += '<div class="cm-dp-card-val">' + esc(dpArr[i]) + '</div>';
        html += '<div class="cm-dp-card-idx">dp[' + i + ']</div>';
        html += renderPointerPillsHTML(ptrMap[i]);
        html += '</div>';
      }
      html += '</div></div></div>';
      this.barsEl.innerHTML = html;
    }

    renderDpCoinsStep(snap) {
      const vis = snap.visual || {};
      const arr = Array.isArray(snap.array) ? snap.array : [];
      const coins = Array.isArray(vis.aux_array) ? vis.aux_array : [1, 2, 5];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const pivotIdx = typeof snap.pivot === 'number' ? snap.pivot : -1;
      const ptrMap = buildPointerMap(vis);

      this.barsEl.className = 'cm-bars cm-vis-host';
      let html = renderTopBarHTML(vis, 'Coin Change DP');

      html += '<div class="cm-coin-chips"><span class="cm-aux-lbl">coins:</span>';
      for (let i = 0; i < coins.length; i++) {
        html += '<span class="cm-coin-pill">' + esc(coins[i]) + '</span>';
      }
      html += '</div>';

      html += '<div class="cm-dp-grid">';
      for (let a = 0; a < arr.length; a++) {
        const val = arr[a];
        const isInf = val >= 99;
        const cls = stateClass(a, snap, activeSet, sortedSet, pivotIdx);
        html += '<div class="cm-dp-cell ' + cls + (isInf ? ' is-inf' : '') + '">';
        html += '<div class="cm-dp-card-idx">amt ' + a + '</div>';
        html += '<div class="cm-dp-card-val">' + (isInf ? '∞' : esc(val)) + '</div>';
        html += renderPointerPillsHTML(ptrMap[a]);
        html += '</div>';
      }
      html += '</div>';
      this.barsEl.innerHTML = html;
    }

    renderStackStep(snap) {
      const vis = snap.visual || {};
      const ansArr = Array.isArray(snap.array) ? snap.array : [];
      const nums = Array.isArray(vis.aux_array) ? vis.aux_array : [];
      const stackIdx = Array.isArray(vis.stack) ? vis.stack : [];
      const stackVals = Array.isArray(vis.stack_vals) ? vis.stack_vals : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const pivotIdx = typeof snap.pivot === 'number' ? snap.pivot : -1;
      const ptrMap = buildPointerMap(vis);
      const inStackSet = new Set(stackIdx);

      this.barsEl.className = 'cm-bars cm-vis-host';
      let html = renderTopBarHTML(vis, 'Monotonic Stack');

      html += '<div class="cm-stack-layout"><div class="cm-stack-arrays">';
      if (nums.length > 0) {
        html += '<div class="cm-dp-row-box"><div class="cm-dp-row-label">nums</div><div class="cm-dp-row-cells">';
        for (let i = 0; i < nums.length; i++) {
          let cls = '';
          if (activeSet.has(i)) cls = snap.type === 'compare' ? 'state-compare' : 'state-pivot';
          else if (inStackSet.has(i)) cls = 'state-pivot';
          html += '<div class="cm-dp-card ' + cls + '"><div class="cm-dp-card-val">' + esc(nums[i]) + '</div><div class="cm-dp-card-idx">[' + i + ']</div>' + renderPointerPillsHTML(ptrMap[i]) + '</div>';
        }
        html += '</div></div>';
      }

      html += '<div class="cm-dp-row-box"><div class="cm-dp-row-label">ans</div><div class="cm-dp-row-cells">';
      for (let i = 0; i < ansArr.length; i++) {
        const cls = stateClass(i, snap, activeSet, sortedSet, pivotIdx);
        html += '<div class="cm-dp-card ' + cls + '"><div class="cm-dp-card-val">' + esc(ansArr[i]) + '</div><div class="cm-dp-card-idx">ans[' + i + ']</div></div>';
      }
      html += '</div></div></div>';

      html += '<div><div class="cm-stack-title">Stack (idx → val)</div><div class="cm-stack-well">';
      if (stackIdx.length === 0) {
        html += '<div style="margin:auto;font-size:11.5px;color:var(--cm-text-muted);font-family:var(--cm-font-mono);">(empty)</div>';
      } else {
        for (let s = 0; s < stackIdx.length; s++) {
          const isTop = s === stackIdx.length - 1;
          const idxVal = stackIdx[s];
          const v = s < stackVals.length ? stackVals[s] : (nums[idxVal] != null ? nums[idxVal] : '?');
          html += '<div class="cm-stack-frame' + (isTop ? ' is-top' : '') + '"><span>[' + esc(idxVal) + ']</span><span>' + esc(v) + '</span></div>';
        }
      }
      html += '</div></div></div>';
      this.barsEl.innerHTML = html;
    }

    renderSieveGridStep(snap) {
      const vis = snap.visual || {};
      const arr = Array.isArray(snap.array) ? snap.array : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const pivotIdx = typeof snap.pivot === 'number' ? snap.pivot : -1;

      this.barsEl.className = 'cm-bars cm-vis-host';
      let html = renderTopBarHTML(vis, 'Sieve of Eratosthenes');
      html += '<div class="cm-sieve-grid">';
      for (let i = 0; i < arr.length; i++) {
        let cls = 'cm-sieve-cell';
        let tag = 'cand';
        if (i < 2) {
          cls += ' is-na';
          tag = 'skip';
        } else if (arr[i] === 0) {
          if (activeSet.has(i) && snap.type === 'set') {
            cls += ' is-crossing';
            tag = '× cross';
          } else {
            cls += ' is-composite';
            tag = 'comp';
          }
        } else {
          if (i === pivotIdx || (activeSet.has(i) && snap.type === 'mark')) {
            cls += ' is-prime-cur';
            tag = 'prime p';
          } else if (sortedSet.has(i)) {
            cls += ' is-prime-done';
            tag = 'PRIME';
          } else {
            tag = 'prime?';
          }
        }
        html += '<div class="' + cls + '"><div class="cm-sieve-num">' + i + '</div><div class="cm-sieve-tag">' + esc(tag) + '</div></div>';
      }
      html += '</div>';
      this.barsEl.innerHTML = html;
    }

    renderGcdFlowStep(snap) {
      const vis = snap.visual || {};
      const arr = Array.isArray(snap.array) ? snap.array : [];
      const orig = Array.isArray(vis.aux_array) ? vis.aux_array : [];
      const activeSet = new Set(Array.isArray(snap.active) ? snap.active : []);
      const sortedSet = new Set(Array.isArray(snap.sorted) ? snap.sorted : []);
      const pivotIdx = typeof snap.pivot === 'number' ? snap.pivot : -1;
      const ptrMap = buildPointerMap(vis);

      this.barsEl.className = 'cm-bars cm-vis-host';
      let html = renderTopBarHTML(vis, 'Euclidean GCD');
      html += '<div class="cm-gcd-formula">' + esc((vis && vis.badge) || snap.message || 'gcd(a, b)') + '</div>';
      html += '<div class="cm-dp-cards-wrap">';

      if (orig.length > 0) {
        html += '<div class="cm-dp-row-box"><div class="cm-dp-row-label">orig</div><div class="cm-dp-row-cells">';
        for (let i = 0; i < orig.length; i++) {
          html += '<div class="cm-dp-card"><div class="cm-dp-card-val">' + esc(orig[i]) + '</div><div class="cm-dp-card-idx">[' + i + ']</div></div>';
        }
        html += '</div></div>';
      }

      html += '<div class="cm-dp-row-box"><div class="cm-dp-row-label">gcd</div><div class="cm-dp-row-cells">';
      for (let i = 0; i < arr.length; i++) {
        const cls = stateClass(i, snap, activeSet, sortedSet, pivotIdx);
        html += '<div class="cm-dp-card ' + cls + '"><div class="cm-dp-card-val">' + esc(arr[i]) + '</div><div class="cm-dp-card-idx">0..' + i + '</div>' + renderPointerPillsHTML(ptrMap[i]) + '</div>';
      }
      html += '</div></div></div>';
      this.barsEl.innerHTML = html;
    }

    renderStep(idx) {
      if (!this.barsEl) return;
      if (this.steps.length === 0) {
        this.barsEl.className = 'cm-bars';
        this.barsEl.innerHTML = '';
        if (this.stepCounterEl) this.stepCounterEl.textContent = '0 / 0';
        if (this.onStepChange) this.onStepChange(null, -1);
        return;
      }

      const snap = this.steps[idx] || this.steps[0];
      const vis = snap.visual || {};
      const mode = vis.mode || (snap.tree ? 'tree' : this.visualMode || 'bars');

      if (snap.tree && Array.isArray(snap.tree.nodes) && snap.tree.nodes.length > 0) {
        this.renderTreeStep(snap);
      } else if (mode === 'line_chart') {
        this.renderLineChartStep(snap);
      } else if (mode === 'jump_track') {
        this.renderJumpTrackStep(snap);
      } else if (mode === 'dp_stairs') {
        this.renderDpStairsStep(snap);
      } else if (mode === 'dp_cards') {
        this.renderDpCardsStep(snap);
      } else if (mode === 'dp_coins') {
        this.renderDpCoinsStep(snap);
      } else if (mode === 'stack') {
        this.renderStackStep(snap);
      } else if (mode === 'sieve_grid') {
        this.renderSieveGridStep(snap);
      } else if (mode === 'gcd_flow') {
        this.renderGcdFlowStep(snap);
      } else {
        this.renderBarsStep(snap);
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
      if (this.onStepChange) {
        this.onStepChange(snap, idx);
      }
    }
  }

  global.CMVisualizer = AlgorithmVisualizer;
})(window);
