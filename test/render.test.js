'use strict';

const test = require('node:test');
const assert = require('node:assert/strict');

const web = require('../integrations/web');
const { saveTemplate, clearTemplates } = require('../lib/store');
const cache = require('../lib/cache');

test.beforeEach(() => {
  clearTemplates();
  cache.clear();
});

test('escapes a placeholder in HTML text', () => {
  saveTemplate('welcome', '<p>Hello, {{name}}!</p>');
  const html = web.render('welcome', { name: '<em>Ada</em>' });
  assert.equal(html, '<p>Hello, &lt;em&gt;Ada&lt;/em&gt;!</p>');
});

test('escapes markup characters in a double-quoted attribute', () => {
  saveTemplate('badge', '<span class="badge" data-label="{{label}}">new</span>');
  const html = web.render('badge', { label: 'A & B <draft>' });
  assert.equal(html, '<span class="badge" data-label="A &amp; B &lt;draft&gt;">new</span>');
});

test('keeps an http link target in an href', () => {
  saveTemplate('link', '<a href="{{url}}">read more</a>');
  const html = web.render('link', { url: 'https://example.test/article' });
  assert.equal(html, '<a href="https://example.test/article">read more</a>');
});

test('reuses a compiled template on repeated renders', () => {
  saveTemplate('reused', '<p>{{name}}</p>');

  const first = web.render('reused', { name: 'first' });
  const second = web.render('reused', { name: 'second' });

  assert.equal(first, '<p>first</p>');
  assert.equal(second, '<p>second</p>');
  assert.equal(cache.size(), 1);
});
