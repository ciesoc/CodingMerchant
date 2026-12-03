/**
 * Coding Merchant Web API Client
 */
(function (global) {
  'use strict';

  async function request(url, opts) {
    const res = await fetch(url, Object.assign({
      headers: { 'Content-Type': 'application/json' }
    }, opts || {}));
    const data = await res.json().catch(function () { return {}; });
    if (!res.ok) {
      throw new Error(data.error || ('HTTP ' + res.status));
    }
    return data;
  }

  const API = {
    getHealth: () => request('/api/health'),
    getSystemInfo: () => request('/api/system/info'),
    getConfig: () => request('/api/config'),
    getThemes: () => request('/api/themes'),
    activateTheme: (theme) => request('/api/themes/activate', { method: 'POST', body: JSON.stringify({ theme }) }),
    getLanguages: () => request('/api/languages'),
    getLanguagePack: (code) => request('/api/languages/' + encodeURIComponent(code)),
    activateLanguage: (language) => request('/api/languages/activate', { method: 'POST', body: JSON.stringify({ language }) }),
    getPackages: () => request('/api/packages'),
    getLesson: (pkg, unit, lesson) => request('/api/packages/' + encodeURIComponent(pkg) + '/lessons/' + encodeURIComponent(unit) + '/' + encodeURIComponent(lesson)),
    execute: (payload) => request('/api/runner/execute', { method: 'POST', body: JSON.stringify(payload) }),
    getHistory: (limit) => request('/api/history?limit=' + (limit || 20)),
    getProgress: () => request('/api/progress'),
    getDraft: (pkg, unit, lesson) => request('/api/drafts/' + encodeURIComponent(pkg) + '/' + encodeURIComponent(unit) + '/' + encodeURIComponent(lesson)),
    saveDraft: (pkg, unit, lesson, code) => request('/api/drafts/' + encodeURIComponent(pkg) + '/' + encodeURIComponent(unit) + '/' + encodeURIComponent(lesson), { method: 'PUT', body: JSON.stringify({ code }) }),
    deleteDraft: (pkg, unit, lesson) => request('/api/drafts/' + encodeURIComponent(pkg) + '/' + encodeURIComponent(unit) + '/' + encodeURIComponent(lesson), { method: 'DELETE' }),
    getExtensions: () => request('/api/extensions'),
    getDocuments: () => request('/api/documents'),
    getDocument: (id) => request('/api/documents/' + encodeURIComponent(id))
  };

  global.CMAPI = API;
})(window);
