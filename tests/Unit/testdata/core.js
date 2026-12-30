'use strict';

const assert = require('node:assert/strict');
const path = require('node:path');
const { page, eventCookie, VERSION } = require('./page.js');

// Two tools of the test's own, one of each category. The second reads the
// address by itself, as most advertising tags do.
const TOOLS = [
  { key: 'probe', category: 'measurement', options: { id: 'P' }, cookies: ['_p', '_p_*'] },
  { key: 'reader', category: 'advertising', options: { id: 'R' }, cookies: ['_r'] },
];

function site(given = {}) {
  const env = page(Object.assign({ tools: TOOLS }, given, { mount: false }));
  env.told = [];
  const tool = (key, extra) => env.api.define(key, Object.assign({
    load: (options, at) => env.told.push([key, 'load', options.id, at.choice]),
    page: (at, first) => env.told.push([key, 'page', at.location, at.referrer, first]),
    event: (event) => env.told.push([key, 'event', event.name, event.id, event.value]),
    stop: () => env.told.push([key, 'stop']),
  }, extra));
  tool('probe', given.probe);
  tool('reader', { readsAddress: true });
  env.of = (key, what) => env.told.filter((call) => call[0] === key && (!what || call[1] === what));
  if (given.mount !== false) env.mount();
  return env;
}

const scenarios = {
  'nothing loads before the choice, and the question is on screen'() {
    const env = site();
    env.idle();
    assert.equal(env.question.hidden, false);
    assert.equal(env.question.options.hidden, true);
    assert.equal(env.question.buttons.save.hidden, true);
    assert.deepEqual(env.told, []);
    assert.deepEqual(env.scripts, []);
    assert.deepEqual(env.written, []);
  },
  'accepting loads both tools and keeps the choice for 180 days'() {
    const env = site();
    env.press('accept');
    assert.equal(env.consentCookie(), VERSION + '.m1.a1');
    assert.match(env.written[0], /Max-Age=15552000; Path=\/; SameSite=Lax; Secure$/);
    assert.equal(env.question.hidden, true);
    assert.equal(env.of('probe', 'load').length, 1);
    assert.equal(env.of('reader', 'load').length, 1);
    assert.deepEqual(env.of('probe', 'page'), [['probe', 'page', 'https://site.example/', '', true]]);
  },
  'refusing loads nothing, is kept, and is not asked again'() {
    const env = site();
    env.press('reject');
    env.idle();
    assert.equal(env.consentCookie(), VERSION + '.m0.a0');
    assert.deepEqual(env.told, []);
    const again = site({ choice: 'm0.a0' });
    again.idle();
    assert.equal(again.question.hidden, true);
    assert.deepEqual(again.told, []);
  },
  'every switch starts off, and saving accepts only what was turned on'() {
    const env = site();
    env.press('configure');
    assert.equal(env.question.options.hidden, false);
    assert.equal(env.question.boxes.measurement.checked, false);
    assert.equal(env.question.boxes.advertising.checked, false);
    env.question.boxes.measurement.checked = true;
    env.press('save');
    assert.equal(env.consentCookie(), VERSION + '.m1.a0');
    assert.equal(env.of('probe', 'load').length, 1);
    assert.equal(env.of('reader').length, 0);
  },
  'an answer about another list of tools is asked again'() {
    const env = site({ cookies: { cookie_consent: 'ffffffff.m1.a1' } });
    env.idle();
    assert.equal(env.question.hidden, false);
    assert.deepEqual(env.told, []);
  },
  'a malformed answer is no answer'() {
    for (const value of ['x', VERSION, VERSION + '.m1', VERSION + '.m2.a1', VERSION + '.m1.a1.z']) {
      const env = site({ cookies: { cookie_consent: value } });
      env.idle();
      assert.equal(env.question.hidden, false, value);
      assert.deepEqual(env.told, [], value);
    }
  },
  'a returning visitor who accepted waits for the page before the tools load'() {
    const env = site({ choice: 'm1.a1' });
    assert.deepEqual(env.told, []);
    env.idle();
    assert.equal(env.of('probe', 'load').length, 1);
    env.idle();
    env.window.fire('pointerdown', {});
    assert.equal(env.of('probe', 'load').length, 1);
  },
  'the first gesture loads the tools without waiting'() {
    const env = site({ choice: 'm1.a0' });
    env.window.fire('scroll', {});
    assert.equal(env.of('probe', 'load').length, 1);
  },
  'withdrawing stops the tools, deletes what they wrote and loads the page again'() {
    const env = site({ choice: 'm1.a1', cookies: { _p: '1', _p_ABC: '2', _r: '3', session: 'keep', _pother: 'keep' }, local: { _p: 'x', other: 'keep' } });
    env.idle();
    env.api.preferences(null);
    assert.equal(env.question.hidden, false);
    assert.equal(env.question.boxes.measurement.checked, true);
    env.question.boxes.measurement.checked = false;
    env.question.boxes.advertising.checked = false;
    env.press('save');
    assert.equal(env.of('probe', 'stop').length, 1);
    assert.equal(env.of('reader', 'stop').length, 1);
    assert.deepEqual([...env.jar.keys()].sort(), ['_pother', 'cookie_consent', 'session']);
    assert.equal(env.window.localStorage.getItem('_p'), null);
    assert.equal(env.window.localStorage.getItem('other'), 'keep');
    assert.equal(env.reloads, 1);
  },
  'cookies are deleted on the host and on its parents'() {
    const env = site({ url: 'https://www.site.example/', choice: 'm0.a0', cookies: { _p: '1' } });
    const deleted = env.written.filter((text) => text.startsWith('_p='));
    assert.deepEqual(deleted, ['_p=; Max-Age=0; Path=/', '_p=; Max-Age=0; Path=/; Domain=www.site.example', '_p=; Max-Age=0; Path=/; Domain=site.example']);
  },
  'nothing runs and nothing is asked in the private area'() {
    for (const url of ['https://site.example/painel', 'https://site.example/conta/senha', 'https://site.example/criar-conta']) {
      const env = site({ url });
      assert.equal(env.question.hidden, true, url);
      const accepted = site({ url, choice: 'm1.a1' });
      accepted.idle();
      assert.deepEqual(accepted.told, [], url);
    }
    const contact = site({ url: 'https://site.example/contato', choice: 'm1.a1' });
    contact.idle();
    assert.equal(contact.of('probe', 'load').length, 1);
    const done = site({ url: 'https://site.example/criar-conta/pronto', choice: 'm1.a1' });
    done.idle();
    assert.equal(done.of('probe', 'load').length, 1);
  },
  'an address with something personal is cleaned, and a tool that reads it is not loaded'() {
    const env = site({ url: 'https://site.example/busca?q=maria&email=maria@x.com&utm_source=google', choice: 'm1.a1' });
    env.idle();
    assert.deepEqual(env.of('probe', 'page'), [['probe', 'page', 'https://site.example/busca?utm_source=google', '', true]]);
    assert.equal(env.of('reader').length, 0);
  },
  'a referrer of the site is cleaned like any other address, and counts'() {
    const env = site({ referrer: 'https://site.example/busca?email=maria@x.com', choice: 'm1.a1' });
    env.idle();
    assert.equal(env.of('probe', 'page')[0][3], 'https://site.example/busca');
    assert.equal(env.of('reader').length, 0);
    const outside = site({ referrer: 'https://www.google.com/search?q=chaveiro', choice: 'm1.a1' });
    outside.idle();
    assert.equal(outside.of('probe', 'page')[0][3], 'https://www.google.com/search');
    assert.equal(outside.of('reader', 'load').length, 1);
  },
  'an event is told to each accepted tool once, with its value'() {
    const env = site({ choice: 'm1.a1' });
    const id = env.api.track({ name: 'purchase', order: 'A-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    assert.equal(id, 'A-1');
    env.api.track({ name: 'purchase', order: 'A-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    assert.deepEqual(env.of('probe', 'event'), [['probe', 'event', 'purchase', 'A-1', 49.9]]);
    assert.deepEqual(env.of('reader', 'event'), [['reader', 'event', 'purchase', 'A-1', 49.9]]);
  },
  'the value follows the currency'() {
    const env = site({ choice: 'm1.a0' });
    env.api.track({ name: 'lead_a', id: 'a', amount: 500, currency: 'JPY' });
    env.api.track({ name: 'lead_b', id: 'b', amount: 1500, currency: 'KWD' });
    assert.deepEqual(env.of('probe', 'event').map((call) => call[4]), [500, 1.5]);
  },
  'an event goes only to the category that was accepted'() {
    const env = site({ choice: 'm1.a0' });
    env.api.track({ name: 'contact' });
    assert.equal(env.of('probe', 'event').length, 1);
    assert.equal(env.of('reader').length, 0);
  },
  'an event before the choice waits in memory: told after a yes, gone after a no'() {
    const yes = site();
    yes.api.track({ name: 'contact', id: 'c1' });
    assert.deepEqual(Object.keys(yes.window.sessionStorage), []);
    assert.deepEqual(yes.told, []);
    yes.press('accept');
    assert.equal(yes.of('probe', 'event').length, 1);
    const no = site();
    no.api.track({ name: 'contact', id: 'c1' });
    no.press('reject');
    no.api.preferences(null);
    no.press('accept');
    assert.equal(no.of('probe', 'event').length, 0);
  },
  'an event after a refusal is told to nobody'() {
    const env = site({ choice: 'm0.a0' });
    assert.equal(env.api.track({ name: 'contact' }), '');
    assert.deepEqual(env.told, []);
    assert.deepEqual(Object.keys(env.window.sessionStorage), []);
  },
  'an event that is not valid is refused, whatever is wrong with it'() {
    const env = site({ choice: 'm1.a1' });
    for (const event of [
      {}, { name: 'Contact' }, { name: 'page_view' }, { name: 'ga_x' }, { name: 'contact', id: 'maria@x.com' },
      { name: 'contact', id: '123.456.789-09' }, { name: 'contact', amount: 10 }, { name: 'contact', amount: 1.5, currency: 'BRL' },
      { name: 'contact', amount: -1, currency: 'BRL' }, { name: 'contact', item: 'maria@x.com' }, { name: 'contact', item: '(11) 98888-7777' },
      { name: 'purchase', amount: 100, currency: 'BRL', order: '1' }, { name: 'purchase', amount: 100, order: '1', item: 'x' },
    ]) assert.equal(env.api.track(event), '', JSON.stringify(event));
    assert.deepEqual(env.told, []);
  },
  'an event in the private area is told on the next public page'() {
    const first = site({ url: 'https://site.example/painel', choice: 'm1.a1' });
    first.api.track({ name: 'sign_up', id: 's1' });
    assert.deepEqual(first.told, []);
    const next = site({ choice: 'm1.a1', session: { 'arandu-analytics': first.window.sessionStorage.getItem('arandu-analytics') } });
    next.idle();
    assert.deepEqual(next.of('probe', 'event'), [['probe', 'event', 'sign_up', 's1', undefined]]);
    assert.equal(next.of('reader', 'event').length, 1);
  },
  'an event waits for the tool that could not load on this page'() {
    const env = site({ url: 'https://site.example/busca?q=x', choice: 'm1.a1' });
    env.api.track({ name: 'contact', id: 'c1' });
    assert.equal(env.of('probe', 'event').length, 1);
    assert.equal(env.of('reader').length, 0);
    assert.equal(env.navigate('/planos'), true);
    assert.equal(env.of('reader').length, 0); // the page it came from is still the referrer
    assert.equal(env.navigate('/sobre'), true);
    assert.equal(env.of('reader', 'event').length, 1);
    assert.equal(env.of('probe', 'event').length, 1);
  },
  'running the file again, as a swap of the page does, changes nothing'() {
    const env = page({
      tools: [{ key: 'linkedin_insight', category: 'advertising', options: { id: '123456', conversions: { contact: '7890123' } }, cookies: [] }],
      choice: 'm0.a1', mount: 'defined',
    });
    env.idle();
    env.navigate('/planos');
    env.again();
    env.api.track({ name: 'contact', id: 'c1' });
    assert.equal(env.scripts.length, 1);
    const last = Array.from(env.window.lintrk.q).pop();
    assert.equal(last[1].conversion_id, 7890123);
  },
  'an event the server left is told by a page whose question is mounted as it is defined'() {
    const event = eventCookie({ name: 'purchase', id: 'P1', amount: 4990, currency: 'BRL', order: 'P1', item: 'Plano' });
    const env = page({
      tools: [{ key: 'openai_ads', category: 'advertising', options: { id: 'pixel_1' }, cookies: [] }],
      choice: 'm0.a1', mount: 'defined', cookies: { analytics_event_1: event },
    });
    const told = Array.from(env.window.oaiq.q, (call) => Array.from(call)).filter((call) => call[0] === 'measure').map((call) => call[1]);
    assert.deepEqual(told, ['page_viewed', 'order_created']);
  },
  'the server tells the browser of an event through a cookie, read once'() {
    const env = site({ choice: 'm1.a1', cookies: { analytics_event_1: eventCookie({ name: 'purchase', id: 'P1', amount: 4990, currency: 'BRL', order: 'P1', item: 'Plano Destaque à vista' }) } });
    assert.deepEqual(env.of('probe', 'event'), [['probe', 'event', 'purchase', 'P1', 49.9]]);
    assert.equal(env.jar.has('analytics_event_1'), false);
    const refused = site({ choice: 'm0.a0', cookies: { analytics_event_1: eventCookie({ name: 'contact', id: 'c' }), analytics_event_2: '%%%' } });
    assert.deepEqual(refused.told, []);
    assert.equal(refused.jar.has('analytics_event_1'), false);
    assert.equal(refused.jar.has('analytics_event_2'), false);
  },
  'an event drawn in the page and an event on a click are told'() {
    const env = site({ choice: 'm1.a0' });
    env.definitions['analytics-event'].mounted({ props: { name: 'contact', id: 'drawn', amount: 0, currency: '', order: '', item: '' } });
    const attributes = { 'data-event': 'contact', 'data-event-id': 'clicked' };
    env.actions['analytics-event']({}, { getAttribute: (name) => (name in attributes ? attributes[name] : null) });
    assert.deepEqual(env.of('probe', 'event').map((call) => call[3]), ['drawn', 'clicked']);
  },
  'a boosted navigation is a page, told with where it came from'() {
    const env = site({ choice: 'm1.a1' });
    env.idle();
    assert.equal(env.navigate('/planos'), true);
    assert.deepEqual(env.of('probe', 'page')[1], ['probe', 'page', 'https://site.example/planos', 'https://site.example/', false]);
    assert.equal(env.of('probe', 'load').length, 1);
    assert.equal(env.navigate('/planos?q=segredo'), false); // reader is loaded and would read it
    assert.deepEqual(env.assigned, ['/planos?q=segredo']);
  },
  'a page seen before the tools loaded is not told twice'() {
    const env = site({ choice: 'm1.a0' });
    env.navigate('/planos');
    assert.deepEqual(env.told, []);
    env.idle();
    assert.equal(env.of('probe', 'page').length, 1);
  },
  'the tools are left behind before the private area'() {
    const env = site({ choice: 'm1.a0' });
    env.idle();
    assert.equal(env.navigate('/painel'), false);
    assert.deepEqual(env.assigned, ['/painel']);
    let stopped = false;
    env.document.fire('ypy:before:history:update', { detail: { history: { type: 'push', path: '/painel/planos' } }, preventDefault() { stopped = true; } });
    assert.equal(stopped, true);
    assert.deepEqual(env.assigned, ['/painel', '/painel/planos']);
  },
  'a document of the private area is replaced when a page may be measured'() {
    const env = site({ url: 'https://site.example/painel', choice: 'm1.a0' });
    assert.equal(env.navigate('/painel/planos'), true);
    assert.equal(env.navigate('/planos'), false);
    const undecided = site({ url: 'https://site.example/painel' });
    assert.equal(undecided.navigate('/planos'), true);
    assert.equal(undecided.question.hidden, false);
    undecided.press('accept');
    assert.equal(undecided.reloads, 1);
    assert.deepEqual(undecided.told, []);
  },
  'going back to an address of the other side loads it again'() {
    const env = site({ choice: 'm1.a0' });
    let stopped = false;
    const back = () => env.document.fire('ypy:before:history:restore', { preventDefault() { stopped = true; } });
    env.at('/painel');
    back();
    assert.equal(stopped, false); // no tool was loaded yet, so there is none to leave behind
    env.at('/');
    env.idle();
    env.at('/painel');
    back();
    assert.equal(stopped, true);
    assert.equal(env.reloads, 1);
  },
  'a visitor who refused navigates as if the package were not there'() {
    const env = site({ choice: 'm0.a0' });
    assert.equal(env.navigate('/painel'), true);
    assert.equal(env.navigate('/busca?email=maria@x.com'), true);
    assert.deepEqual(env.assigned, []);
    assert.deepEqual(env.told, []);
  },
  'a tool that throws does not take the others with it'() {
    const env = site({ choice: 'm1.a1', probe: { load() { throw new Error('broken'); } } });
    env.idle();
    assert.equal(env.of('reader', 'load').length, 1);
    assert.equal(env.errors.length, 1);
  },
  'the page can read the choice'() {
    assert.equal(site().api.choice(), null);
    assert.deepEqual(Object.assign({}, site({ choice: 'm1.a0' }).api.choice()), { measurement: true, advertising: false });
  },
};

// The addresses both sides clean: tests/Unit/address_test.go reads the same
// file.
for (const c of require(path.join(__dirname, 'addresses.json'))) {
  scenarios['address: ' + c.raw] = () => {
    const env = site({ url: 'https://site.example' + c.raw, choice: 'm1.a1' });
    env.idle();
    assert.equal(env.of('probe', 'page')[0][2], 'https://site.example' + c.address);
    assert.equal(env.of('reader', 'load').length, c.clean ? 1 : 0);
  };
}

module.exports = scenarios;
