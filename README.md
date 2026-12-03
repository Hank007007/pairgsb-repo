# ctxbraid-render

Server-side template rendering for the operations console.

Templates are authored in the console, stored in the template table and
rendered by id:

```js
const { saveTemplate, renderForWeb, renderForEmail, renderForPreview } = require('ctxbraid-render');

saveTemplate('welcome', '<p>Hello, {{name}}!</p>');

renderForWeb('welcome', { name: 'Ada' });
renderForEmail('welcome', { name: 'Ada' });
renderForPreview('welcome', { name: 'Ada' });
```

Placeholders are written `{{path.to.field}}`. The context a placeholder
occupies is decided by the template parser, so the same field can be bound in
several positions in one template.

## Layout

| Path | Purpose |
| --- | --- |
| `lib/compile.js` | Splits a template into text and placeholders, assigns contexts |
| `lib/escape.js` | Escape functions for each context |
| `lib/url.js` | Link policy |
| `lib/linkify.js` | Turns plain-text links into anchors |
| `lib/cache.js` | Compiled-template cache |
| `lib/render.js` | Segment renderer shared by the entry points |
| `lib/store.js` | Template table |
| `lib/safe-html.js` | Trusted-markup marker type |
| `integrations/web.js` | Console page fragments |
| `integrations/email.js` | Email bodies |
| `integrations/preview.js` | Console preview pane |

The rules the renderer is expected to satisfy are in
[`docs/escaping-model.md`](docs/escaping-model.md).

## Tests

```sh
node --test
```
