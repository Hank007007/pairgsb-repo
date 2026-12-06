'use strict';

const {
  HTML_TEXT,
  ATTR_DQ,
  ATTR_SQ,
  ATTR_UNQUOTED,
  JS_STRING,
} = require('./contexts');
const { CompileError } = require('./errors');

const PLACEHOLDER = /\{\{\s*([A-Za-z_$][A-Za-z0-9_$.]*)\s*\}\}/g;
const SCRIPT_CLOSE = /<\/script\s*>/i;

/**
 * Scan the attribute values in a start tag. Each range records the attribute
 * name, the span its value occupies, and the quote character that opens the
 * value.
 */
function findAttributeValues(tagText) {
  const ranges = [];
  const n = tagText.length;
  let p = 1;

  while (p < n && /[A-Za-z0-9:-]/.test(tagText[p])) p += 1;

  while (p < n) {
    while (p < n && /\s/.test(tagText[p])) p += 1;
    if (p >= n) break;
    if (tagText[p] === '>') break;
    if (tagText[p] === '/' && tagText[p + 1] === '>') break;

    const nameStart = p;
    while (p < n && !/[\s=/>]/.test(tagText[p])) p += 1;
    const name = tagText.slice(nameStart, p);
    if (name === '') {
      p += 1;
      continue;
    }

    while (p < n && /\s/.test(tagText[p])) p += 1;
    if (tagText[p] !== '=') continue;
    p += 1;
    while (p < n && /\s/.test(tagText[p])) p += 1;

    const quote = tagText[p];
    if (quote === '"' || quote === "'") {
      const start = p + 1;
      let end = tagText.indexOf(quote, start);
      if (end === -1) end = n;
      ranges.push({ name, start, end, quote });
      p = end + 1;
    } else {
      const start = p;
      while (p < n && !/[\s>]/.test(tagText[p])) p += 1;
      ranges.push({ name, start, end: p, quote: null });
    }
  }

  return ranges;
}

/**
 * Split character data into text segments and slots. Placeholders found here
 * occupy the HTML text context.
 */
function pushCharacterData(segments, chunk) {
  let local = 0;
  PLACEHOLDER.lastIndex = 0;
  let match;
  while ((match = PLACEHOLDER.exec(chunk)) !== null) {
    if (match.index > local) {
      segments.push({ type: 'text', value: chunk.slice(local, match.index) });
    }
    segments.push({ type: 'slot', name: match[1], context: HTML_TEXT, attr: null });
    local = match.index + match[0].length;
  }
  if (local < chunk.length) {
    segments.push({ type: 'text', value: chunk.slice(local) });
  }
}

/**
 * Split the body of a <script> element into text segments and slots. A
 * placeholder there is bound as the contents of a JavaScript string.
 */
function pushScriptBody(segments, body) {
  let local = 0;
  PLACEHOLDER.lastIndex = 0;
  let match;
  while ((match = PLACEHOLDER.exec(body)) !== null) {
    if (match.index > local) {
      segments.push({ type: 'text', value: body.slice(local, match.index) });
    }
    segments.push({ type: 'slot', name: match[1], context: JS_STRING, attr: null });
    local = match.index + match[0].length;
  }
  if (local < body.length) {
    segments.push({ type: 'text', value: body.slice(local) });
  }
}

/**
 * Split a start tag into text segments and slots. A placeholder that falls
 * inside a quoted attribute value (double or single quotes) is bound to that
 * attribute with the matching quote context. A placeholder inside an
 * unquoted attribute value is rejected at compile time: attribute values
 * containing placeholders must be quoted
 * (docs/escaping-model.md section 3.4).
 */
function pushStartTag(segments, tagText, tagOffset = 0) {
  const ranges = findAttributeValues(tagText);
  let local = 0;
  PLACEHOLDER.lastIndex = 0;
  let match;
  while ((match = PLACEHOLDER.exec(tagText)) !== null) {
    if (match.index > local) {
      segments.push({ type: 'text', value: tagText.slice(local, match.index) });
    }
    const range = ranges.find((candidate) => (
      match.index >= candidate.start && match.index < candidate.end
    ));
    if (range && range.quote === '"') {
      segments.push({ type: 'slot', name: match[1], context: ATTR_DQ, attr: range.name });
    } else if (range && range.quote === "'") {
      segments.push({ type: 'slot', name: match[1], context: ATTR_SQ, attr: range.name });
    } else if (range && range.quote === null) {
      throw new CompileError(
        `placeholder {{${match[1]}}} appears in the unquoted attribute "${range.name}"; `
          + `attribute values must be quoted, for example ${range.name}="{{${match[1]}}}"`,
        tagOffset + match.index,
      );
    } else {
      segments.push({ type: 'slot', name: match[1], context: HTML_TEXT, attr: null });
    }
    local = match.index + match[0].length;
  }
  if (local < tagText.length) {
    segments.push({ type: 'text', value: tagText.slice(local) });
  }
}

/**
 * Assign a context to every placeholder in a template and return the
 * resulting text and slot segments.
 *
 * The walk looks for element markup between the "<" and ">" that delimit a
 * tag. Character data between tags is HTML text. A start tag is examined for
 * attribute values. A <script> element's body is treated as JavaScript
 * source.
 */
function classifyContexts(template) {
  if (typeof template !== 'string') {
    throw new CompileError('template source must be a string');
  }

  const segments = [];
  const n = template.length;
  let i = 0;
  let textStart = 0;

  while (i < n) {
    if (template[i] !== '<') {
      i += 1;
      continue;
    }

    const tagEnd = template.indexOf('>', i + 1);
    if (tagEnd === -1) break;

    const tagText = template.slice(i, tagEnd + 1);
    const opening = /^<([A-Za-z][A-Za-z0-9:-]*)/.exec(tagText);
    const closing = /^<\//.test(tagText);

    if (!opening && !closing) {
      i += 1;
      continue;
    }

    pushCharacterData(segments, template.slice(textStart, i));

    if (closing) {
      segments.push({ type: 'text', value: tagText });
      i = tagEnd + 1;
      textStart = i;
      continue;
    }

    pushStartTag(segments, tagText, i);
    i = tagEnd + 1;

    if (opening[1].toLowerCase() === 'script') {
      SCRIPT_CLOSE.lastIndex = 0;
      const close = SCRIPT_CLOSE.exec(template.slice(i));
      const bodyEnd = close ? i + close.index : n;
      pushScriptBody(segments, template.slice(i, bodyEnd));
      if (close) {
        segments.push({ type: 'text', value: close[0] });
        i = bodyEnd + close[0].length;
      } else {
        i = n;
      }
    }

    textStart = i;
  }

  pushCharacterData(segments, template.slice(textStart));
  return segments;
}

/**
 * Compile a template into the form the renderer consumes.
 */
function compile(template) {
  const segments = classifyContexts(template);
  const slots = segments.filter((segment) => segment.type === 'slot');
  return { template, segments, slots };
}

module.exports = {
  compile,
  classifyContexts,
  PLACEHOLDER_SOURCE: '\\{\\{\\s*([A-Za-z_$][A-Za-z0-9_$.]*)\\s*\\}\\}',
  ATTR_UNQUOTED,
  CompileError,
};
