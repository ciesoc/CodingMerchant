/**
 * Coding Merchant Web-Vendor: Pure JS Lightweight Markdown Renderer
 * Zero external dependencies. Integrates with CMHighlight when present.
 */
(function (global) {
  'use strict';

  function escapeHTML(str) {
    return String(str)
      .replace(/&/g, '&amp;')
      .replace(/</g, '&lt;')
      .replace(/>/g, '&gt;')
      .replace(/"/g, '&quot;');
  }

  function renderInline(text) {
    var s = escapeHTML(text);
    // Inline code
    var codeStash = [];
    s = s.replace(/`([^`]+)`/g, function (_, code) {
      var id = codeStash.length;
      codeStash.push('<code class="cm-md-inline-code">' + code + '</code>');
      return '\u0001CODE' + id + '\u0001';
    });
    // Links [label](url)
    s = s.replace(/\[([^\]]+)\]\(([^)]+)\)/g, '<a href="$2" target="_blank" rel="noopener">$1</a>');
    // Bold **text**
    s = s.replace(/\*\*([^*]+)\*\*/g, '<strong>$1</strong>');
    // Italic *text*
    s = s.replace(/\*([^*]+)\*/g, '<em>$1</em>');

    s = s.replace(/\u0001CODE(\d+)\u0001/g, function (_, idx) {
      return codeStash[Number(idx)] || '';
    });
    return s;
  }

  function render(markdown) {
    var lines = String(markdown || '').replace(/\r\n/g, '\n').split('\n');
    var html = [];
    var i = 0;

    while (i < lines.length) {
      var line = lines[i];

      // Fenced code block
      var fence = line.match(/^```(\w*)/);
      if (fence) {
        var lang = fence[1] || 'text';
        var codeLines = [];
        i++;
        while (i < lines.length && !/^```/.test(lines[i])) {
          codeLines.push(lines[i]);
          i++;
        }
        i++;
        var rawCode = codeLines.join('\n');
        var renderedCode = (global.CMHighlight && lang !== 'text')
          ? global.CMHighlight.highlight(rawCode, lang)
          : escapeHTML(rawCode);
        html.push('<pre class="cm-md-pre"><div class="cm-md-code-lang">' + escapeHTML(lang) + '</div><code>' + renderedCode + '</code></pre>');
        continue;
      }

      // Horizontal rule
      if (/^---+$/.test(line.trim())) {
        html.push('<hr class="cm-md-hr">');
        i++;
        continue;
      }

      // Headings
      var h = line.match(/^(#{1,6})\s+(.+)$/);
      if (h) {
        var level = h[1].length;
        var text = h[2].trim();
        var slug = text.toLowerCase().replace(/[^a-z0-9\u4e00-\u9fa5]+/g, '-').replace(/^-|-$/g, '');
        html.push('<h' + level + ' id="' + escapeHTML(slug) + '">' + renderInline(text) + '</h' + level + '>');
        i++;
        continue;
      }

      // Markdown Table
      if (line.trim().indexOf('|') === 0 && i + 1 < lines.length && /^\s*\|[\s\-:|]+\|\s*$/.test(lines[i + 1])) {
        var headers = line.trim().slice(1, -1).split('|').map(function (c) { return c.trim(); });
        i += 2;
        var rows = [];
        while (i < lines.length && lines[i].trim().indexOf('|') === 0) {
          rows.push(lines[i].trim().slice(1, -1).split('|').map(function (c) { return c.trim(); }));
          i++;
        }
        var tbl = '<div class="cm-md-table-wrap"><table class="cm-md-table"><thead><tr>' +
          headers.map(function (hd) { return '<th>' + renderInline(hd) + '</th>'; }).join('') +
          '</tr></thead><tbody>' +
          rows.map(function (r) {
            return '<tr>' + r.map(function (c) { return '<td>' + renderInline(c) + '</td>'; }).join('') + '</tr>';
          }).join('') +
          '</tbody></table></div>';
        html.push(tbl);
        continue;
      }

      // Blockquote
      if (/^>\s?/.test(line)) {
        var quoteLines = [];
        while (i < lines.length && /^>\s?/.test(lines[i])) {
          quoteLines.push(lines[i].replace(/^>\s?/, ''));
          i++;
        }
        html.push('<blockquote class="cm-md-quote">' + quoteLines.map(renderInline).join('<br>') + '</blockquote>');
        continue;
      }

      // Unordered list
      if (/^\s*[-*]\s+/.test(line)) {
        var items = [];
        while (i < lines.length && /^\s*[-*]\s+/.test(lines[i])) {
          items.push('<li>' + renderInline(lines[i].replace(/^\s*[-*]\s+/, '')) + '</li>');
          i++;
        }
        html.push('<ul class="cm-md-list">' + items.join('') + '</ul>');
        continue;
      }

      // Ordered list
      if (/^\s*\d+\.\s+/.test(line)) {
        var oitems = [];
        while (i < lines.length && /^\s*\d+\.\s+/.test(lines[i])) {
          oitems.push('<li>' + renderInline(lines[i].replace(/^\s*\d+\.\s+/, '')) + '</li>');
          i++;
        }
        html.push('<ol class="cm-md-list">' + oitems.join('') + '</ol>');
        continue;
      }

      // Blank line
      if (line.trim() === '') {
        i++;
        continue;
      }

      // Paragraph
      var para = [];
      while (i < lines.length && lines[i].trim() !== '' && !/^(#|```|>|\s*[-*]\s|\s*\d+\.\s|---+$)/.test(lines[i])) {
        para.push(lines[i]);
        i++;
      }
      html.push('<p>' + renderInline(para.join(' ')) + '</p>');
    }

    return html.join('\n');
  }

  global.CMMarkdown = {
    render: render
  };
})(window);
