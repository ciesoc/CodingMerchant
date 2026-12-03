/**
 * Coding Merchant Sample Extension: welcome_badge
 */
(function () {
  if (!window.CodingMerchant || !window.CodingMerchant.registerExtension) {
    return;
  }

  window.CodingMerchant.registerExtension('welcome_badge', {
    onInit: function (ctx) {
      var slot = document.getElementById('cm-extension-appbar-slot');
      if (!slot) return;

      var badge = document.createElement('span');
      badge.className = 'cm-ext-pill';
      badge.title = 'Extension: welcome_badge v1.0.0';
      badge.textContent = (ctx && ctx.info && ctx.info.app_tag) ? ctx.info.app_tag : 'v20261203 - Alpha';
      slot.appendChild(badge);

      if (ctx && ctx.info && ctx.info.platform) {
        badge.setAttribute('data-platform', ctx.info.platform);
      }
    },
    onRunComplete: function (result) {
      if (result && result.status === 'ok') {
        console.debug('[welcome_badge] Execution captured', (result.steps || []).length, 'steps via', result.engine);
      }
    }
  });
})();
