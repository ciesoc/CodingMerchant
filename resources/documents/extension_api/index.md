# Extension API & Plugin Development Guide

Coding Merchant features a hot-discoverable plugin system rooted at `resources/extensions/`. Every subdirectory containing an `extension.json` manifest is automatically scanned by `internal/loader` and exposed to the frontend runtime.

---

## 1. Directory Layout

```text
resources/extensions/<your_plugin_id>/
├── extension.json    # Manifest, permissions, and hook declarations
└── main.js           # Browser entry script mounted automatically on load
```

---

## 2. Manifest Contract (`extension.json`)

```json
{
  "id": "welcome_badge",
  "name": "Welcome Badge",
  "version": "v1.0.0",
  "author": "Ciesoc",
  "description": "Displays the active build version pill in the App Bar.",
  "enabled": true,
  "permissions": ["ui:appbar", "storage:kv", "hooks:runner"],
  "hooks": {
    "onInit": "mountWelcomeBadge"
  }
}
```

### Supported Permissions

- `ui:appbar` — Mount widgets into `#cm-extension-appbar-slot`
- `ui:home` — Mount cards into `#cm-extension-home-slot`
- `storage:kv` — Read/write persistent key-value pairs via `/api/extensions/{id}/kv`
- `hooks:runner` — Subscribe to code execution lifecycle events

---

## 3. Frontend Extension SDK (`window.CodingMerchant`)

Register your extension inside `main.js`:

```javascript
window.CodingMerchant.registerExtension('my_plugin', {
  onInit: function (ctx) {
    // ctx.info -> /api/system/info payload
    // ctx.api  -> CodingMerchant API client
    console.log('Mounted on', ctx.info.platform);
  },
  onLessonLoad: function (lesson) {
    // Invoked in workspace.html when a lesson is opened
  },
  onRunComplete: function (result) {
    // Invoked after /api/runner/execute finishes
  }
});
```

---

## 4. Writing Custom Algorithm Packages & Probes

You can also extend Coding Merchant with custom algorithm packages under `resources/codes/<package_id>/`. Any stdout line emitted with the `__CM_TRACE__:` prefix followed by JSON is rendered by `visualizer.js`:

```cpp
__CM_TRACE__:{"step":1,"type":"compare","array":[5,3,8],"active":[0,1],"sorted":[],"pivot":-1,"message":"Compare index 0 and 1"}
```

Use `libraries/cpp/cm_tracer.h` for C++ or `libraries/go/cmtracer` for Go to emit snapshots effortlessly.
