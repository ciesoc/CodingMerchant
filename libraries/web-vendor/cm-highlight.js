/**
 * Coding Merchant Web-Vendor: Pure JS Lightweight Syntax Highlighter
 * Zero dependencies. Supports C++, Go, JavaScript, Python, JSON, Bash.
 */
(function (global) {
  'use strict';

  function escapeHTML(str) {
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;');
  }

  var KEYWORDS = {
    cpp: /\b(alignas|alignof|and|asm|auto|bool|break|case|catch|char|class|const|constexpr|continue|default|delete|do|double|else|enum|explicit|export|extern|false|float|for|friend|goto|if|inline|int|long|mutable|namespace|new|noexcept|nullptr|operator|private|protected|public|register|return|short|signed|sizeof|static|struct|switch|template|this|throw|true|try|typedef|typename|union|unsigned|using|virtual|void|volatile|while|std|vector|string|size_t)\b/g,
    go: /\b(break|case|chan|const|continue|default|defer|else|fallthrough|for|func|go|goto|if|import|interface|map|package|range|return|select|struct|switch|type|var|true|false|nil|iota|int|string|bool|byte|rune|error|any|len|cap|make|append|copy)\b/g,
    js: /\b(async|await|break|case|catch|class|const|continue|debugger|default|delete|do|else|export|extends|false|finally|for|function|if|import|in|instanceof|let|new|null|return|static|super|switch|this|throw|true|try|typeof|undefined|var|void|while|yield)\b/g,
    python: /\b(and|as|assert|async|await|break|class|continue|def|del|elif|else|except|False|finally|for|from|global|if|import|in|is|lambda|None|nonlocal|not|or|pass|raise|return|True|try|while|with|yield|len|range|print)\b/g
  };

  function detectLang(lang) {
    var l = String(lang || '').toLowerCase();
    if (l.indexOf('c++') !== -1 || l === 'cpp' || l === 'c') return 'cpp';
    if (l.indexOf('go') !== -1) return 'go';
    if (l.indexOf('js') !== -1 || l.indexOf('javascript') !== -1) return 'js';
    if (l.indexOf('py') !== -1) return 'python';
    if (l.indexOf('json') !== -1) return 'json';
    return 'cpp';
  }

  function highlight(code, lang) {
    var kind = detectLang(lang);
    var src = String(code || '');
    var tokens = [];

    function stash(html) {
      var idx = tokens.length;
      tokens.push(html);
      return '\u0000CMTOK' + idx + '\u0000';
    }

    var safe = escapeHTML(src);

    // Preprocessor directives for C++
    if (kind === 'cpp') {
      safe = safe.replace(/^(\s*#.*)$/gm, function (m) {
        return stash('<span class="cm-hl-meta">' + m + '</span>');
      });
    }

    // Multi-line comments
    if (kind !== 'python' && kind !== 'json') {
      safe = safe.replace(/\/\*[\s\S]*?\*\//g, function (m) {
        return stash('<span class="cm-hl-comment">' + m + '</span>');
      });
    }

    // Strings
    safe = safe.replace(/("(?:\\.|[^"\\])*"|'(?:\\.|[^'\\])*')/g, function (m) {
      return stash('<span class="cm-hl-string">' + m + '</span>');
    });

    // Single-line comments
    if (kind === 'python') {
      safe = safe.replace(/(#.*)$/gm, function (m) {
        return stash('<span class="cm-hl-comment">' + m + '</span>');
      });
    } else if (kind !== 'json') {
      safe = safe.replace(/(\/\/.*)$/gm, function (m) {
        return stash('<span class="cm-hl-comment">' + m + '</span>');
      });
    }

    // Numbers
    safe = safe.replace(/\b(\d+(?:\.\d+)?)\b/g, '<span class="cm-hl-number">$1</span>');

    // Keywords
    if (KEYWORDS[kind]) {
      safe = safe.replace(KEYWORDS[kind], '<span class="cm-hl-keyword">$1</span>');
    }

    // Macros like CM_COMPARE
    safe = safe.replace(/\b(CM_[A-Z0-9_]+)\b/g, '<span class="cm-hl-macro">$1</span>');

    // Restore stashed tokens
    safe = safe.replace(/\u0000CMTOK(\d+)\u0000/g, function (_, idx) {
      return tokens[Number(idx)] || '';
    });

    return safe;
  }

  global.CMHighlight = {
    highlight: highlight,
    escapeHTML: escapeHTML
  };
})(window);
