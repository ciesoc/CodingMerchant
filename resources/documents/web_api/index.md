# Coding Merchant Web API Reference

> **Base URL**: `http://localhost:7963/api`  
> **Release**: `v20261203 - Alpha · Build 20261203`  
> **Content-Type**: `application/json; charset=utf-8`

Coding Merchant exposes a pure Go RESTful Web API powered by the standard library `net/http` server and persisted with `modernc.org/sqlite`.

---

## 1. System & Health

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/health` | Liveness check returning status, uptime, and build tag |
| `GET` | `/api/system/info` | Returns app metadata, OS/Arch, detected toolchains, and SQLite statistics |

### Example Response (`GET /api/system/info`)

```json
{
  "app": {
    "name": "Coding Merchant",
    "channel": "Alpha",
    "build": "20261203"
  },
  "platform": "windows_amd64",
  "port": 7963,
  "toolchains": {
    "cpp": { "name": "g++", "available": false },
    "go": { "name": "go", "available": true }
  }
}
```

---

## 2. Configuration, Themes & Languages

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/config` | Read `configs/main.json`, `languages.json`, `themes.json` |
| `GET` | `/api/themes` | List discovered themes from `resources/themes/` |
| `POST` | `/api/themes/activate` | Set active theme (`{"theme":"Pure"}`) |
| `GET` | `/api/languages` | List language packs from `resources/languages/` |
| `GET` | `/api/languages/{code}` | Fetch full i18n token dictionary for a language |
| `POST` | `/api/languages/activate` | Set active UI language (`{"language":"zh_cn"}`) |

---

## 3. Algorithm Packages & Sandbox Runner

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/packages` | Scan `resources/codes/` and return packages, units, and lessons |
| `GET` | `/api/packages/{pkg}/lessons/{unit}/{lesson}` | Get lesson metadata and source code |
| `POST` | `/api/runner/execute` | Compile/run code in an isolated sandbox and return `__CM_TRACE__` snapshots |

### Execute Request (`POST /api/runner/execute`)

```json
{
  "package_id": "cpp_standard",
  "unit_id": "01_sorting",
  "lesson_id": "01_bubble_sort",
  "language": "C++",
  "code": "...",
  "input_array": [64, 34, 25, 12, 22, 11, 90]
}
```

---

## 4. Drafts, Progress & History (SQLite)

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/history` | List recent execution runs from `data/merchant.db` |
| `DELETE` | `/api/history` | Clear run history table |
| `GET` | `/api/drafts/{pkg}/{unit}/{lesson}` | Load saved user draft code |
| `PUT` | `/api/drafts/{pkg}/{unit}/{lesson}` | Save user draft code (`{"code":"..."}`) |
| `GET` | `/api/progress` | Retrieve per-lesson completion & run counts |

---

## 5. Extensions & Documents

| Method | Endpoint | Description |
| :--- | :--- | :--- |
| `GET` | `/api/extensions` | List plugins discovered in `resources/extensions/` |
| `GET` | `/api/extensions/{id}/kv` | Read extension key-value storage |
| `PUT` | `/api/extensions/{id}/kv` | Write extension key-value entry (`{"key":"k","value":"v"}`) |
| `GET` | `/api/documents` | List Markdown documentation modules |
| `GET` | `/api/documents/{id}` | Fetch raw Markdown content & metadata |
