'use strict';

// A stand-in for the page, for the script the package serves. No browser and no
// network: the document is a handful of objects, a third party's script is a tag
// that was asked for and never arrives, and the scenario reads what was asked.

const fs = require('node:fs');
const vm = require('node:vm');
const { webcrypto } = require('node:crypto');

const source = fs.readFileSync(process.argv[2], 'utf8');

function target(extra) {
  const listeners = {};
  // The descriptors are copied, not the values: a cookie jar is a getter.
  return Object.defineProperties({
    listeners,
    addEventListener(name, fn) { (listeners[name] = listeners[name] || []).push(fn); },
    removeEventListener(name, fn) { listeners[name] = (listeners[name] || []).filter((f) => f !== fn); },
    fire(name, event) { for (const fn of (listeners[name] || []).slice()) fn(Object.assign({ type: name }, event)); },
  }, Object.getOwnPropertyDescriptors(extra || {}));
}

function storage(entries) {
  const area = Object.assign(Object.create({
    getItem(name) { return Object.prototype.hasOwnProperty.call(this, name) ? this[name] : null; },
    setItem(name, value) { this[name] = String(value); },
    removeItem(name) { delete this[name]; },
  }), entries);
  return area;
}

// The names of the parts of the question, as components.Consent draws them.
function question(categories) {
  const buttons = {};
  for (const name of ['accept', 'reject', 'configure', 'save']) {
    buttons[name] = { hidden: false, getAttribute: () => name, focus() {} };
    buttons[name].closest = () => buttons[name];
  }
  const boxes = {};
  for (const name of categories) boxes[name] = { checked: false, focus() {} };
  const options = { hidden: true };
  const element = target({
    hidden: true, buttons, boxes, options,
    querySelector(selector) {
      let m = selector.match(/\[data-consent="(\w+)"\]/);
      if (m) return buttons[m[1]] || null;
      m = selector.match(/data-category="(\w+)"/);
      if (m) return boxes[m[1]] || null;
      return selector.includes('data-consent-part="options"') ? options : null;
    },
  });
  return element;
}

const VERSION = '0a1b2c3d';

// page builds the stand-in and mounts the question in it.
//
//   url, referrer, title   where the visitor is
//   choice                 'm1.a1' and the like, or undefined for no answer
//   cookies                other cookies already there
//   tools                  the tools of props, [{key, category, options, cookies}]
//   session, local         entries of the two storages
//   documentURL            what this document was loaded from, when not url
//   mount                  false leaves the question out, and 'defined' mounts
//                          it as it is defined, as a page already read does
function page(given = {}) {
  const env = { scripts: [], reloads: 0, assigned: [], errors: [], definitions: {}, actions: {}, jar: new Map(), written: [] };
  const url = new URL(given.url || 'https://site.example/');
  const tools = given.tools || [];
  env.jar = new Map(Object.entries(given.cookies || {}));
  if (given.choice) env.jar.set('cookie_consent', VERSION + '.' + given.choice);

  const location = {
    get href() { return url.href; }, get origin() { return url.origin; }, get pathname() { return url.pathname; },
    get search() { return url.search; }, get hash() { return url.hash; }, get hostname() { return url.hostname; },
    get protocol() { return url.protocol; },
    assign(to) { env.assigned.push(to); }, reload() { env.reloads++; },
  };
  const document = target({
    title: given.title || 'Página', referrer: given.referrer || '', readyState: 'complete',
    head: { appendChild(tag) { env.scripts.push(tag); } },
    createElement: (name) => target({ tagName: name.toUpperCase() }),
    contains: () => true,
    get cookie() { return [...env.jar].map(([name, value]) => name + '=' + value).join('; '); },
    set cookie(text) {
      env.written.push(text);
      const [pair, ...attributes] = text.split('; ');
      const at = pair.indexOf('=');
      if (attributes.includes('Max-Age=0')) env.jar.delete(pair.slice(0, at));
      else env.jar.set(pair.slice(0, at), pair.slice(at + 1));
    },
  });
  const idle = [];
  const window = target({
    document, location, URL, Intl, atob, console: { error: (text) => env.errors.push(String(text)), warn() {} },
    crypto: webcrypto, sessionStorage: storage(given.session), localStorage: storage(given.local),
    requestIdleCallback: (fn) => { idle.push(fn); }, setTimeout: (fn) => { fn(); return 0; }, clearTimeout() {},
    performance: { getEntriesByType: () => [{ name: given.documentURL || url.href }] },
    CustomEvent: class {},
  });
  window.window = window;
  window.arandu = { ui: {
    define: (name, hooks) => {
      env.definitions[name] = hooks;
      if (given.mount === 'defined' && name === 'analytics-consent') env.mount();
    },
    action: (name, fn) => { env.actions[name] = fn; },
  } };

  const categories = ['measurement', 'advertising'].filter((name) => tools.some((tool) => tool.category === name));
  env.props = {
    cookie: 'cookie_consent', version: VERSION, days: 180, tools,
    private: ['/painel', '/conta', '/criar-conta'], public: given.public || ['/criar-conta/pronto'], parameters: given.parameters || ['categoria'],
  };
  env.document = document;
  env.window = window;
  env.consentCookie = () => env.jar.get('cookie_consent') || '';
  env.idle = () => idle.splice(0).forEach((fn) => fn());
  env.mount = () => {
    env.question = question(categories);
    env.context = { element: env.question, props: JSON.parse(JSON.stringify(env.props)) };
    env.definitions['analytics-consent'].mounted(env.context);
  };
  env.press = (name) => env.question.fire('click', { target: env.question.buttons[name] });
  // navigate is a boosted navigation: it answers whether YPY was left to do it.
  env.navigate = (to) => {
    let stopped = false;
    const event = { preventDefault() { stopped = true; } };
    const next = new URL(to, url.href);
    document.fire('ypy:before:request', Object.assign({ detail: { ctx: { request: {
      method: 'GET', action: next.pathname + next.search, headers: { 'YPY-Boosted': 'true' } } } } }, event));
    if (stopped) return false;
    document.fire('ypy:before:history:update', Object.assign({ detail: { history: { type: 'push', path: next.pathname + next.search } } }, event));
    if (stopped) return false;
    url.href = next.href;
    env.mount(); // the layout draws the question again
    document.fire('ypy:finally:request', {});
    return true;
  };
  // at moves the address without a navigation, as the browser's back does.
  env.at = (to) => { url.href = new URL(to, url.href).href; };
  env.srcs = () => env.scripts.map((tag) => tag.src);
  vm.runInContext(source, vm.createContext(window));
  env.api = window.arandu.analytics;
  if (given.mount === undefined) env.mount();
  // again is a navigation that swapped the script's own tag: it runs once more.
  env.again = () => vm.runInContext(source, window);
  return env;
}

// calls is what a queue function was called with, as plain arrays.
const calls = (list) => JSON.parse(JSON.stringify(list.map((entry) => Array.from(entry))));

// eventCookie is what Track writes for an event.
const eventCookie = (event) => Buffer.from(JSON.stringify(event)).toString('base64url');

module.exports = { page, calls, eventCookie, VERSION };
