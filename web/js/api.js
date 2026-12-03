/**
 * Coding Merchant Web API Client
 */
(function (global) {
  'use strict';

  async function request(url, opts) {
    const res = await fetch(url, Object.assign({
      headers: { 'Content-Type': 'application/json' },
      credentials: 'same-origin'
    }, opts || {}));
    const data = await res.json().catch(function () { return {}; });
    if (!res.ok) {
      const err = new Error(data.error || ('HTTP ' + res.status));
      err.status = res.status;
      err.code = data.code || '';
      throw err;
    }
    return data;
  }

  const API = {
    getHealth: () => request('/api/health'),
    getSystemInfo: () => request('/api/system/info'),
    getConfig: () => request('/api/config'),
    updateConfig: (payload) => request('/api/config', { method: 'PUT', body: JSON.stringify(payload) }),
    getSetupStatus: () => request('/api/setup/status'),
    checkSetupUpdate: (payload) => request('/api/setup/check-update', { method: 'POST', body: JSON.stringify(payload || {}) }),
    completeSetup: (payload) => request('/api/setup/complete', { method: 'POST', body: JSON.stringify(payload || {}) }),
    resetSetup: () => request('/api/setup/reset', { method: 'POST' }),
    getSecurityStatus: () => request('/api/security/status'),
    unlockSecurity: (password) => request('/api/security/unlock', { method: 'POST', body: JSON.stringify({ password }) }),
    lockSecurity: () => request('/api/security/lock', { method: 'POST' }),
    updateSecurityPassword: (payload) => request('/api/security/password', { method: 'POST', body: JSON.stringify(payload || {}) }),
    getThemes: () => request('/api/themes'),
    activateTheme: (theme) => request('/api/themes/activate', { method: 'POST', body: JSON.stringify({ theme }) }),
    getLanguages: () => request('/api/languages'),
    getLanguagePack: (code) => request('/api/languages/' + encodeURIComponent(code)),
    activateLanguage: (language) => request('/api/languages/activate', { method: 'POST', body: JSON.stringify({ language }) }),
    getPackages: () => request('/api/packages'),
    getLesson: (pkg, unit, lesson) => request('/api/packages/' + encodeURIComponent(pkg) + '/lessons/' + encodeURIComponent(unit) + '/' + encodeURIComponent(lesson)),
    execute: (payload) => request('/api/runner/execute', { method: 'POST', body: JSON.stringify(payload) }),
    getHistory: (limit) => request('/api/history?limit=' + (limit || 20)),
    clearHistory: () => request('/api/history', { method: 'DELETE' }),
    getProgress: () => request('/api/progress'),
    getDraft: (pkg, unit, lesson, mode) => request('/api/drafts/' + encodeURIComponent(pkg) + '/' + encodeURIComponent(unit) + '/' + encodeURIComponent(lesson) + (mode ? ('?mode=' + encodeURIComponent(mode)) : '')),
    saveDraft: (pkg, unit, lesson, code, mode) => request('/api/drafts/' + encodeURIComponent(pkg) + '/' + encodeURIComponent(unit) + '/' + encodeURIComponent(lesson) + (mode ? ('?mode=' + encodeURIComponent(mode)) : ''), { method: 'PUT', body: JSON.stringify({ code, mode }) }),
    deleteDraft: (pkg, unit, lesson, mode) => request('/api/drafts/' + encodeURIComponent(pkg) + '/' + encodeURIComponent(unit) + '/' + encodeURIComponent(lesson) + (mode ? ('?mode=' + encodeURIComponent(mode)) : ''), { method: 'DELETE' }),
    getExtensions: () => request('/api/extensions'),
    toggleExtension: (id, enabled) => request('/api/extensions/' + encodeURIComponent(id) + '/toggle', { method: 'POST', body: JSON.stringify({ enabled }) }),
    getDocuments: () => request('/api/documents'),
    getDocument: (id) => request('/api/documents/' + encodeURIComponent(id))
  };

  global.CMAPI = API;
})(window);
