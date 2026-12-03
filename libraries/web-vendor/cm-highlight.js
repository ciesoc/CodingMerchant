/**
 * Coding Merchant Web-Vendor: Pure JS Lightweight Syntax Highlighter
 * Zero dependencies. Supports C++, Go, JavaScript, Python, JSON, Bash.
 * Single-pass tokenizer prevents HTML attribute/entity collisions.
 */
(function (global) {
  'use strict';

  function escapeHTML(str) {
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;');
  }

  var KEYWORDS_PATTERN = {
    cpp: '\\b(?:alignas|alignof|and|asm|auto|bool|break|case|catch|char|class|const|constexpr|continue|default|delete|do|double|else|enum|explicit|export|extern|false|float|for|friend|goto|if|inline|int|long|mutable|namespace|new|noexcept|nullptr|operator|private|protected|public|register|return|short|signed|sizeof|static|struct|switch|template|this|throw|true|try|typedef|typename|union|unsigned|using|virtual|void|volatile|while|std|vector|string|size_t|NULL)\\b',
    java: '\\b(?:abstract|assert|boolean|break|byte|case|catch|char|class|const|continue|default|do|double|else|enum|extends|false|final|finally|float|for|if|implements|import|instanceof|int|interface|long|new|null|package|private|protected|public|return|short|static|super|switch|this|throw|throws|true|try|var|void|while|String|Math|Arrays|List|ArrayList|ArrayDeque)\\b',
    go: '\\b(?:break|case|chan|const|continue|default|defer|else|fallthrough|for|func|go|goto|if|import|interface|map|package|range|return|select|struct|switch|type|var|true|false|nil|iota|int|string|bool|byte|rune|error|any|len|cap|make|append|copy)\\b',
    js: '\\b(?:async|await|break|case|catch|class|const|continue|debugger|default|delete|do|else|export|extends|false|finally|for|function|if|import|in|instanceof|let|new|null|return|static|super|switch|this|throw|true|try|typeof|undefined|var|void|while|yield)\\b',
    python: '\\b(?:and|as|assert|async|await|break|class|continue|def|del|elif|else|except|False|finally|for|from|global|if|import|in|is|lambda|None|nonlocal|not|or|pass|raise|return|True|try|while|with|yield|len|range|print)\\b',
    json: '\\b(?:true|false|null)\\b'
  };

  function detectLang(lang) {
    var l = String(lang || '').toLowerCase().trim();
    if (l.indexOf('c++') !== -1 || l === 'cpp' || l === 'c') return 'cpp';
    if (l.indexOf('java') !== -1 && l.indexOf('javascript') === -1) return 'java';
    if (l.indexOf('go') !== -1) return 'go';
    if (l.indexOf('js') !== -1 || l.indexOf('javascript') !== -1) return 'js';
    if (l.indexOf('py') !== -1) return 'python';
    if (l.indexOf('json') !== -1) return 'json';
    return 'cpp';
  }

  function buildRegex(kind) {
    var parts = [];
    if (kind === 'cpp') {
      parts.push('(?<meta>^[ \\t]*#[^\\r\\n]*)');
    }
    if (kind !== 'python' && kind !== 'json') {
      parts.push('(?<mcomment>\\/\\*[\\s\\S]*?\\*\\/)');
    }
    parts.push('(?<str>"(?:\\\\[\\s\\S]|[^"\\\\])*"|\'(?:\\\\[\\s\\S]|[^\'\\\\])*\')');
    if (kind === 'python') {
      parts.push('(?<scomment>#[^\\r\\n]*)');
    } else if (kind !== 'json') {
      parts.push('(?<scomment>\\/\\/[^\\r\\n]*)');
    }
    parts.push('(?<macro>\\bCM_[A-Z0-9_]+\\b)');
    if (KEYWORDS_PATTERN[kind]) {
      parts.push('(?<kw>' + KEYWORDS_PATTERN[kind] + ')');
    }
    parts.push('(?<num>\\b\\d+(?:\\.\\d+)?\\b)');
    return new RegExp(parts.join('|'), 'gm');
  }

  var REGEX_CACHE = {};

  function highlight(code, lang) {
    var kind = detectLang(lang);
    var src = String(code || '');
    if (!REGEX_CACHE[kind]) {
      REGEX_CACHE[kind] = buildRegex(kind);
    }
    var re = REGEX_CACHE[kind];
    re.lastIndex = 0;

    var out = '';
    var last = 0;
    var match;
    while ((match = re.exec(src)) !== null) {
      if (match.index > last) {
        out += escapeHTML(src.slice(last, match.index));
      }
      var g = match.groups || {};
      var cls = 'cm-hl-keyword';
      if (g.meta) cls = 'cm-hl-meta';
      else if (g.mcomment || g.scomment) cls = 'cm-hl-comment';
      else if (g.str) cls = 'cm-hl-string';
      else if (g.macro) cls = 'cm-hl-macro';
      else if (g.num) cls = 'cm-hl-number';
      else if (g.kw) cls = 'cm-hl-keyword';

      out += '<span class="' + cls + '">' + escapeHTML(match[0]) + '</span>';
      last = match.index + match[0].length;
      if (match[0].length === 0) {
        re.lastIndex++;
      }
    }
    if (last < src.length) {
      out += escapeHTML(src.slice(last));
    }
    return out;
  }

  global.CMHighlight = {
    highlight: highlight,
    escapeHTML: escapeHTML
  };
})(window);
