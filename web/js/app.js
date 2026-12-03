/**
 * Coding Merchant Global Runtime
 * Initializes themes, i18n language tokens, GCP Console Drawer, Global Omnibox Search, and Extensions SDK.
 */
(function (global) {
  'use strict';

  const registeredExtensions = {};
  let currentTokens = {};
  let currentLangCode = 'zh_cn';
  let currentInfo = null;
  let searchIndex = [];

  function escapeHTML(str) {
    return String(str == null ? '' : str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;')
      .replace(/'/g, '&#39;');
  }

  const SDK = {
    api: global.CMAPI,
    escapeHTML: escapeHTML,
    t: function (key, fallback) {
      return Object.prototype.hasOwnProperty.call(currentTokens, key)
        ? currentTokens[key]
        : (fallback || key);
    },
    getLanguageCode: function () {
      return currentLangCode;
    },
    registerExtension: function (id, hooks) {
      registeredExtensions[id] = hooks || {};
      if (currentInfo && registeredExtensions[id].onInit) {
        try {
          registeredExtensions[id].onInit({ info: currentInfo, api: global.CMAPI, t: SDK.t });
        } catch (err) {
          console.error('[Extension:' + id + '] onInit error:', err);
        }
      }
    },
    emitHook: function (hookName, payload) {
      Object.keys(registeredExtensions).forEach(function (id) {
        const ext = registeredExtensions[id];
        if (ext && typeof ext[hookName] === 'function') {
          try {
            ext[hookName](payload);
          } catch (err) {
            console.error('[Extension:' + id + '] ' + hookName + ' error:', err);
          }
        }
      });
    },
    applyI18n: applyI18nToDOM,
    promptSecurityPassword: promptSecurityPassword,
    ready: null
  };

  global.CodingMerchant = SDK;

  function promptSecurityPassword(opts) {
    opts = opts || {};
    return new Promise(function (resolve) {
      const backdrop = document.createElement('div');
      backdrop.className = 'cm-modal-backdrop';

      const card = document.createElement('div');
      card.className = 'cm-modal-card';

      const titleEl = document.createElement('h3');
      titleEl.className = 'cm-modal-title';
      titleEl.textContent = opts.title || SDK.t('security.modal_title', '需要安全密码验证');

      const descEl = document.createElement('p');
      descEl.className = 'cm-modal-desc';
      descEl.textContent = opts.desc || SDK.t('security.modal_desc', '请输入安全保护密码以继续操作。验证通过后，当前浏览器将在 3 小时内免重复输入。');

      const input = document.createElement('input');
      input.type = 'password';
      input.className = 'cm-input';
      input.style.width = '100%';
      input.style.height = '40px';
      input.placeholder = SDK.t('security.modal_placeholder', '输入安全保护密码');
      input.autocomplete = 'current-password';

      const errEl = document.createElement('div');
      errEl.className = 'cm-modal-error';

      const actions = document.createElement('div');
      actions.className = 'cm-modal-actions';

      const cancelBtn = document.createElement('button');
      cancelBtn.type = 'button';
      cancelBtn.className = 'cm-btn';
      cancelBtn.textContent = SDK.t('security.modal_cancel', '取消');

      const confirmBtn = document.createElement('button');
      confirmBtn.type = 'button';
      confirmBtn.className = 'cm-btn cm-btn-primary';
      confirmBtn.textContent = SDK.t('security.modal_confirm', '验证并解锁');

      actions.appendChild(cancelBtn);
      actions.appendChild(confirmBtn);
      card.appendChild(titleEl);
      card.appendChild(descEl);
      card.appendChild(input);
      card.appendChild(errEl);
      card.appendChild(actions);
      backdrop.appendChild(card);
      document.body.appendChild(backdrop);

      function cleanup(result) {
        backdrop.remove();
        resolve(result);
      }

      cancelBtn.addEventListener('click', function () { cleanup(false); });
      backdrop.addEventListener('click', function (e) {
        if (e.target === backdrop) cleanup(false);
      });

      async function submit() {
        const pwd = input.value;
        if (!pwd) {
          errEl.textContent = SDK.t('security.modal_placeholder', '输入安全保护密码');
          input.focus();
          return;
        }
        confirmBtn.disabled = true;
        errEl.textContent = '';
        try {
          const res = await global.CMAPI.unlockSecurity(pwd);
          cleanup(res && res.unlocked ? res : true);
        } catch (err) {
          errEl.textContent = (err && err.message) || 'Invalid password';
          input.select();
        } finally {
          confirmBtn.disabled = false;
        }
      }

      confirmBtn.addEventListener('click', submit);
      input.addEventListener('keydown', function (e) {
        if (e.key === 'Enter') {
          e.preventDefault();
          submit();
        } else if (e.key === 'Escape') {
          cleanup(false);
        }
      });

      setTimeout(function () { input.focus(); }, 30);
    });
  }

  function applyThemeCSS(cssURL) {
    let link = document.getElementById('cm-theme-css');
    if (!link) {
      link = document.createElement('link');
      link.id = 'cm-theme-css';
      link.rel = 'stylesheet';
      document.head.appendChild(link);
    }
    if (cssURL && link.getAttribute('href') !== cssURL) {
      link.setAttribute('href', cssURL);
    }
  }

  function applyI18nToDOM(root) {
    const scope = root || document;
    scope.querySelectorAll('[data-i18n]').forEach(function (el) {
      const key = el.getAttribute('data-i18n');
      if (key) {
        el.textContent = SDK.t(key, el.textContent);
      }
    });
    scope.querySelectorAll('[data-i18n-placeholder]').forEach(function (el) {
      const key = el.getAttribute('data-i18n-placeholder');
      if (key) {
        el.setAttribute('placeholder', SDK.t(key, el.getAttribute('placeholder')));
      }
    });
  }

  async function loadLanguage(code) {
    const pack = await global.CMAPI.getLanguagePack(code);
    currentLangCode = pack.code || code;
    currentTokens = pack.tokens || {};
    applyI18nToDOM(document);
    document.documentElement.setAttribute('lang', currentLangCode.replace('_', '-'));
  }

  function setupSwitchers(themesResp, langsResp) {
    const themeSel = document.getElementById('cm-theme-select');
    if (themeSel && Array.isArray(themesResp.themes)) {
      themeSel.innerHTML = '';
      themesResp.themes.forEach(function (t) {
        const opt = document.createElement('option');
        opt.value = t.id;
        opt.textContent = t.name + ' (' + t.version + ')';
        if (t.id === themesResp.active) opt.selected = true;
        themeSel.appendChild(opt);
      });
      themeSel.addEventListener('change', async function () {
        const chosen = themeSel.value;
        await global.CMAPI.activateTheme(chosen);
        const target = themesResp.themes.find(function (t) { return t.id === chosen; });
        if (target) applyThemeCSS(target.css_url);
      });
    }

    const langSel = document.getElementById('cm-lang-select');
    if (langSel && Array.isArray(langsResp.languages)) {
      langSel.innerHTML = '';
      langsResp.languages.forEach(function (l) {
        const opt = document.createElement('option');
        opt.value = l.code;
        opt.textContent = l.name;
        if (l.code === langsResp.active) opt.selected = true;
        langSel.appendChild(opt);
      });
      langSel.addEventListener('change', async function () {
        const chosen = langSel.value;
        await global.CMAPI.activateLanguage(chosen);
        await loadLanguage(chosen);
        document.dispatchEvent(new CustomEvent('cm:language-changed', { detail: { code: chosen } }));
      });
    }
  }

  function setupDrawerToggle() {
    const toggleBtn = document.getElementById('cm-drawer-toggle');
    if (!toggleBtn) return;
    if (localStorage.getItem('cm_drawer_collapsed') === '1') {
      document.body.classList.add('cm-drawer-collapsed');
    }
    toggleBtn.addEventListener('click', function () {
      document.body.classList.toggle('cm-drawer-collapsed');
      localStorage.setItem('cm_drawer_collapsed', document.body.classList.contains('cm-drawer-collapsed') ? '1' : '0');
    });
  }

  function setupOmnibox(packages, docs) {
    const input = document.getElementById('cm-omnibox-input');
    const dropdown = document.getElementById('cm-omnibox-dropdown');
    if (!input || !dropdown) return;

    searchIndex = [];
    (packages || []).forEach(function (pkg) {
      searchIndex.push({
        label: pkg.name,
        meta: pkg.language + ' Pack',
        href: '/workspace?pkg=' + encodeURIComponent(pkg.id)
      });
      (pkg.units || []).forEach(function (u) {
        (u.lessons || []).forEach(function (l) {
          searchIndex.push({
            label: l.title,
            meta: pkg.language + ' · ' + u.title,
            href: '/workspace?pkg=' + encodeURIComponent(pkg.id)
          });
        });
      });
    });
    (docs || []).forEach(function (d) {
      searchIndex.push({
        label: d.title,
        meta: 'Developer Docs',
        href: '/docs?doc=' + encodeURIComponent(d.id)
      });
    });

    function renderResults(query) {
      const q = String(query || '').trim().toLowerCase();
      const hits = (q
        ? searchIndex.filter(function (item) {
            return item.label.toLowerCase().indexOf(q) !== -1 || item.meta.toLowerCase().indexOf(q) !== -1;
          })
        : searchIndex
      ).slice(0, 8);

      if (hits.length === 0) {
        dropdown.innerHTML = '<div style="padding:10px 12px;font-size:12px;color:var(--cm-text-muted);">No matching resources</div>';
      } else {
        dropdown.innerHTML = hits.map(function (h) {
          return '<a class="cm-omnibox-item" href="' + escapeHTML(h.href) + '">' +
            '<span>' + escapeHTML(h.label) + '</span>' +
            '<span class="cm-chip">' + escapeHTML(h.meta) + '</span>' +
          '</a>';
        }).join('');
      }
      dropdown.classList.add('open');
    }

    input.addEventListener('focus', function () { renderResults(input.value); });
    input.addEventListener('input', function () { renderResults(input.value); });
    document.addEventListener('click', function (e) {
      if (!e.target.closest('.cm-omnibox-wrap')) {
        dropdown.classList.remove('open');
      }
    });
    document.addEventListener('keydown', function (e) {
      if (e.key === '/' && document.activeElement.tagName !== 'INPUT' && document.activeElement.tagName !== 'TEXTAREA') {
        e.preventDefault();
        input.focus();
      }
    });
  }

  function mountExtensions(exts) {
    (exts || []).forEach(function (ext) {
      if (!ext.enabled || !ext.script_url) return;
      const script = document.createElement('script');
      script.src = ext.script_url;
      script.async = true;
      document.body.appendChild(script);
    });
  }

  async function init() {
    setupDrawerToggle();

    const [themesResp, langsResp, infoResp, extsResp, pkgsResp, docsResp] = await Promise.all([
      global.CMAPI.getThemes(),
      global.CMAPI.getLanguages(),
      global.CMAPI.getSystemInfo(),
      global.CMAPI.getExtensions(),
      global.CMAPI.getPackages(),
      global.CMAPI.getDocuments()
    ]);

    if (infoResp && infoResp.initialized === false && window.location.pathname !== '/setup' && window.location.pathname !== '/setup.html') {
      window.location.replace('/setup');
      return null;
    }

    currentInfo = infoResp;

    const activeTheme = (themesResp.themes || []).find(function (t) { return t.id === themesResp.active; })
      || (themesResp.themes || [])[0];
    if (activeTheme) {
      applyThemeCSS(activeTheme.css_url);
    }

    await loadLanguage(langsResp.active || 'zh_cn');
    setupSwitchers(themesResp, langsResp);
    setupOmnibox(pkgsResp.packages || [], docsResp.documents || []);
    mountExtensions(extsResp.extensions || []);

    return {
      info: infoResp,
      themes: themesResp,
      languages: langsResp,
      extensions: extsResp.extensions || [],
      packages: pkgsResp.packages || [],
      documents: docsResp.documents || []
    };
  }

  SDK.ready = init().catch(function (err) {
    console.error('[CodingMerchant] initialization failed:', err);
  });
})(window);
