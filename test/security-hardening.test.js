'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const web = require('../integrations/web');
const email = require('../integrations/email');
const preview = require('../integrations/preview');
const { saveTemplate, clearTemplates } = require('../lib/store');
const cache = require('../lib/cache');
const { compile, classifyContexts } = require('../lib/compile');
const { CompileError } = require('../lib/errors');
const { isSafeUrl } = require('../lib/url');
const { linkify } = require('../lib/linkify');
const { escapeAttr, escapeJs } = require('../lib/escape');
const { safeHtml, isSafeHTML } = require('../lib/safe-html');
const library = require('../index');

const ENTRIES = { web, email, preview };

test.beforeEach(() => {
  clearTemplates();
  cache.clear();
});

function renderAll(id, data) {
  return {
    web: web.render(id, data),
    email: email.render(id, data),
    preview: preview.render(id, data),
  };
}

test('classifies every documented context from template position', () => {
  const segments = classifyContexts(
    "<p>{{text}}</p><a title='{{single}}' href=\"{{double}}\">x</a><script>var s = '{{js}}';</script>",
  );
  const slots = segments.filter((segment) => segment.type === 'slot');
  assert.deepEqual(
    slots.map((slot) => [slot.name, slot.context, slot.attr]),
    [
      ['text', 'html_text', null],
      ['single', 'attr_sq', 'title'],
      ['double', 'attr_dq', 'href'],
      ['js', 'js_string', null],
    ],
  );
});

test('same name in different positions gets different escaping', () => {
  saveTemplate('positions', "{{x}}<span title='{{x}}'>t</span>");
  const output = web.render('positions', { x: 'a\'b"c' });
  assert.equal(
    output,
    'a&#39;b&quot;c<span title=\'a&#39;b&quot;c\'>t</span>',
  );
});

test('single-quoted attributes follow the attribute context and link policy', () => {
  saveTemplate('sq-title', "<span title='{{label}}'>new</span>");
  assert.equal(
    web.render('sq-title', { label: "x' onmouseover='alert(1)" }),
    '<span title=\'x&#39; onmouseover=&#39;alert(1)\'>new</span>',
  );

  saveTemplate('sq-href', "<a href='{{u}}'>点这里</a>");
  for (const entry of Object.values(ENTRIES)) {
    assert.equal(entry.render('sq-href', { u: 'javascript:alert(1)' }), "<a href=''>点这里</a>");
    assert.equal(entry.render('sq-href', { u: 'https://example.com' }), "<a href='https://example.com'>点这里</a>");
  }
});

test('unquoted attribute placeholders fail at compile time with template id', () => {
  assert.throws(
    () => compile('<a href={{u}}>点这里</a>'),
    (error) => error instanceof CompileError && /unquoted attribute/i.test(error.message),
  );

  saveTemplate('unquoted', '<a href={{u}}>点这里</a>');
  for (const [name, entry] of Object.entries(ENTRIES)) {
    assert.throws(
      () => entry.render('unquoted', { u: 'x' }),
      (error) => {
        assert.ok(error instanceof CompileError, `${name} should throw CompileError`);
        assert.match(error.message, /template "unquoted"/);
        assert.match(error.message, /unquoted attribute/i);
        assert.equal(typeof error.position, 'number');
        return true;
      },
      `${name} should reject the unquoted template`,
    );
  }
  assert.equal(cache.get('unquoted'), null, 'failed compilation must not be cached');
});

test('attribute escaping neutralizes quote injection in all entries', () => {
  assert.equal(escapeAttr('"&\'<>'), '&quot;&amp;&#39;&lt;&gt;');

  saveTemplate('attr-quote', '<a href="{{u}}">x</a>');
  const payload = '/x" onclick="alert(1)';
  const expected = '<a href="/x&quot; onclick=&quot;alert(1)">x</a>';
  assert.deepEqual(renderAll('attr-quote', { u: payload }), {
    web: expected,
    email: expected,
    preview: expected,
  });

  saveTemplate('data-label', '<span data-label="{{label}}">new</span>');
  assert.equal(
    web.render('data-label', { label: 'A" B\' C' }),
    '<span data-label="A&quot; B&#39; C">new</span>',
  );
});

test('JavaScript string escaping blocks script block termination and separators', () => {
  assert.equal(escapeJs('</script>'), '<\\/script>');
  assert.equal(escapeJs('a\u2028b\u2029c'), 'a\\u2028b\\u2029c');
  assert.equal(escapeJs('"\'\\'), '\\"\\\'\\\\');

  saveTemplate('script', '<script>var s = "{{x}}";</script>');
  const output = web.render('script', { x: '</script><img src=x onerror=alert(1)>' });
  assert.equal(
    output,
    '<script>var s = "<\\/script><img src=x onerror=alert(1)>";</script>',
  );
  assert.ok(!output.includes('</script><img'));

  const separatorOutput = web.render('script', { x: 'a\u2028b' });
  assert.ok(separatorOutput.includes('a\\u2028b'));
});

test('shared link policy accepts only the documented targets', () => {
  for (const safe of [
    'http://example.com',
    'https://example.com/path?q=1',
    'HTTPS://EXAMPLE.COM',
    'mailto:ops@example.com',
    'tel:+8613800000000',
    '/',
    '/path/to/page',
    '/path?x=1#frag',
  ]) {
    assert.equal(isSafeUrl(safe), true, `expected safe: ${safe}`);
  }

  for (const unsafe of [
    'javascript:alert(1)',
    'JavaScript:alert(1)',
    'http:javascript:alert(1)',
    'java\tscript:alert(1)',
    'java\nscript:alert(1)',
    '&#106;avascript:alert(1)',
    '//evil.example',
    '///evil.example',
    '\\\\evil.example',
    'data:text/html,<script>alert(1)</script>',
    'vbscript:msgbox(1)',
    'ftp://example.com',
    '  https://example.com',
    '\x00https://example.com',
    '',
    null,
  ]) {
    assert.equal(isSafeUrl(unsafe), false, `expected unsafe: ${JSON.stringify(unsafe)}`);
  }
});

test('all three entries apply the same link policy to href values', () => {
  saveTemplate('links', '<a href="{{u}}">go</a>');
  const rejected = [
    'javascript:alert(1)',
    'http:javascript:alert(1)',
    'java\tscript:alert(1)',
    '&#106;avascript:alert(1)',
    '//evil.example',
    'data:text/html,x',
  ];
  for (const value of rejected) {
    const expected = '<a href="">go</a>';
    assert.deepEqual(renderAll('links', { u: value }), {
      web: expected,
      email: expected,
      preview: expected,
    }, `vector ${JSON.stringify(value)} must be rejected by every entry`);
  }

  const safe = 'https://example.com/article';
  const expectedSafe = `<a href="${safe}">go</a>`;
  assert.deepEqual(renderAll('links', { u: safe }), {
    web: expectedSafe,
    email: expectedSafe,
    preview: expectedSafe,
  });
});

test('linkify applies the policy after escaping and re-escapes the match', () => {
  assert.equal(linkify('javascript:alert(1)'), 'javascript:alert(1)');
  assert.equal(linkify('//evil.example'), '//evil.example');
  assert.equal(
    linkify('see https://example.com/path'),
    'see <a href="https://example.com/path">https://example.com/path</a>',
  );

  saveTemplate('text-links', '<p>{{x}}</p>');
  assert.equal(
    web.render('text-links', { x: '文本里写 javascript:alert(1) 哦' }),
    '<p>文本里写 javascript:alert(1) 哦</p>',
  );
  assert.equal(
    web.render('text-links', { x: 'visit https://example.com' }),
    '<p>visit <a href="https://example.com">https://example.com</a></p>',
  );

  const breakout = web.render('text-links', { x: 'https://x.com/a"onerror=alert(1)' });
  assert.ok(!breakout.includes('"onerror'));
  assert.equal((breakout.match(/"/g) || []).length, 2);
});

test('cache reuses a compilation only for its exact source', () => {
  saveTemplate('stale', '<p>{{x}}</p>');
  assert.equal(web.render('stale', { x: 'first' }), '<p>first</p>');

  saveTemplate('stale', '<div class="new">{{x}}</div>');
  assert.equal(web.render('stale', { x: 'second' }), '<div class="new">second</div>');
  assert.equal(cache.get('stale').template, '<div class="new">{{x}}</div>');
  assert.equal(cache.size(), 1);
});

test('editing a template refreshes context assignments, not just text', () => {
  saveTemplate('ctx-refresh', '<p>{{x}}</p>');
  assert.equal(web.render('ctx-refresh', { x: 'javascript:alert(1)' }), '<p>javascript:alert(1)</p>');

  saveTemplate('ctx-refresh', '<a href="{{x}}">link</a>');
  assert.equal(web.render('ctx-refresh', { x: 'javascript:alert(1)' }), '<a href="">link</a>');
  assert.equal(
    web.render('ctx-refresh', { x: 'https://example.com' }),
    '<a href="https://example.com">link</a>',
  );
});

test('a failed compilation does not block a later valid save of the same id', () => {
  saveTemplate('repairable', '<a href={{u}}>x</a>');
  assert.throws(() => web.render('repairable', { u: 'x' }), CompileError);

  saveTemplate('repairable', '<a href="{{x}}">ok</a>');
  assert.equal(web.render('repairable', { x: 'https://example.com' }), '<a href="https://example.com">ok</a>');
});

test('only the library SafeHTML marker bypasses escaping', () => {
  const trusted = safeHtml('<img src=x onerror=alert(1)>');
  assert.ok(isSafeHTML(trusted));
  assert.equal(isSafeHTML({ __safe: true }), false);

  saveTemplate('trusted', '<p>{{x}}</p>');
  const expectedTrusted = '<p><img src=x onerror=alert(1)></p>';
  assert.deepEqual(renderAll('trusted', { x: trusted }), {
    web: expectedTrusted,
    email: expectedTrusted,
    preview: expectedTrusted,
  });

  const qaData = { __safe: true, x: '<img src=x onerror=alert(1)>' };
  const expectedEscaped = '<p>&lt;img src=x onerror=alert(1)&gt;</p>';
  assert.deepEqual(renderAll('trusted', qaData), {
    web: expectedEscaped,
    email: expectedEscaped,
    preview: expectedEscaped,
  });

  const fakingObject = { toString: () => '<img src=x onerror=alert(1)>' };
  assert.equal(
    web.render('trusted', { x: fakingObject }),
    '<p>&lt;img src=x onerror=alert(1)&gt;</p>',
  );
});

test('three entry points produce identical output for a mixed-context template', () => {
  saveTemplate('mixed', [
    '<section>',
    '<h1>{{title}}</h1>',
    "<p class='note'>{{body}}</p>",
    '<a href="{{link}}">open</a>',
    '<script>track("{{event}}");</script>',
    '</section>',
  ].join('\n'));
  const data = {
    title: 'Hello <world>',
    body: 'quote " and \' and </script>-ish',
    link: 'https://example.com/path?a=1&b=2',
    event: 'click"x</script><img src=x onerror=alert(1)>',
  };
  const outputs = renderAll('mixed', data);
  assert.equal(outputs.email, outputs.web);
  assert.equal(outputs.preview, outputs.web);
  assert.ok(outputs.web.includes('&lt;world&gt;'));
  assert.ok(outputs.web.includes('&quot;'));
  assert.ok(outputs.web.includes('<\\/script>'));
  assert.ok(!outputs.web.includes('</script><img'));
});

test('public index surface exposes the shared machinery', () => {
  assert.equal(library.renderForWeb, web.render);
  assert.equal(library.renderForEmail, email.render);
  assert.equal(library.renderForPreview, preview.render);
  assert.equal(library.isSafeUrl, isSafeUrl);
  assert.equal(library.linkify, linkify);
  assert.equal(typeof library.compile, 'function');
  assert.equal(typeof library.safeHtml, 'function');
});
