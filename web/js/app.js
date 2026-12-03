/**
 * Coding Merchant Global Runtime
 * Initializes themes, i18n language tokens, and extensions SDK.
 */
(function (global) {
  'use strict';

  const registeredExtensions = {};
  let currentTokens = {};
  let currentLangCode = 'zh_cn';
  let currentInfo = null;

  const SDK = {
    api: global.CMAPI,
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
    ready: null
  };

  global.CodingMerchant = SDK;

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
    const [themesResp, langsResp, infoResp, extsResp] = await Promise.all([
      global.CMAPI.getThemes(),
      global.CMAPI.getLanguages(),
      global.CMAPI.getSystemInfo(),
      global.CMAPI.getExtensions()
    ]);

    currentInfo = infoResp;

    const activeTheme = (themesResp.themes || []).find(function (t) { return t.id === themesResp.active; })
      || (themesResp.themes || [])[0];
    if (activeTheme) {
      applyThemeCSS(activeTheme.css_url);
    }

    await loadLanguage(langsResp.active || 'zh_cn');
    setupSwitchers(themesResp, langsResp);
    mountExtensions(extsResp.extensions || []);

    return {
      info: infoResp,
      themes: themesResp,
      languages: langsResp,
      extensions: extsResp.extensions || []
    };
  }

  SDK.ready = init().catch(function (err) {
    console.error('[CodingMerchant] initialization failed:', err);
  });
})(window);
