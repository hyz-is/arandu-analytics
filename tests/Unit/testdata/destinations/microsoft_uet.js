'use strict';

const assert = require('node:assert/strict');
const { page } = require('../page.js');

const TOOLS = [{ key: 'microsoft_uet', category: 'advertising', options: { id: '12345678' }, cookies: ['_uetsid', '_uetvid'] }];
const site = (given) => page(Object.assign({ tools: TOOLS, choice: 'm0.a1' }, given));
const plain = (value) => JSON.parse(JSON.stringify(value));

// arrive is bat.js: UET keeps what it was given and every push after it.
function arrive(env) {
  const seen = { given: null, pushed: [] };
  env.window.UET = function (given) { seen.given = given; this.push = (...values) => { seen.pushed.push(plain(values)); }; };
  env.scripts[0].fire('load', {});
  return seen;
}

module.exports = {
  'loads only for a yes, with the consent before the tag'() {
    const refused = site({ choice: 'm1.a0' });
    refused.idle();
    assert.deepEqual(refused.srcs(), []);
    const env = site();
    env.idle();
    assert.deepEqual(env.srcs(), ['https://bat.bing.com/bat.js']);
    assert.deepEqual(plain(env.window.uetq), ['consent', 'default', { ad_storage: 'denied' }, 'consent', 'update', { ad_storage: 'granted' }]);
    const seen = arrive(env);
    assert.equal(seen.given.ti, '12345678');
    assert.equal(seen.given.enableAutoSpaTracking, false);
    assert.deepEqual(seen.pushed, [['pageLoad']]);
  },
  'each later page is told once'() {
    const env = site();
    env.idle();
    const seen = arrive(env);
    env.navigate('/planos');
    assert.deepEqual(seen.pushed.slice(1), [['event', 'page_view', { page_path: '/planos' }]]);
  },
  'events carry their standard names, and a purchase its value'() {
    const env = site();
    env.idle();
    const seen = arrive(env);
    env.api.track({ name: 'sign_up', id: 's1' });
    env.api.track({ name: 'contact', id: 'c1' });
    env.api.track({ name: 'purchase', order: 'P-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    assert.deepEqual(seen.pushed.slice(1), [
      ['event', 'sign_up', {}], ['event', 'generate_lead', {}],
      ['event', 'purchase', { revenue_value: 49.9, currency: 'BRL', transaction_id: 'P-1' }],
    ]);
  },
  'does not load on an address it should not read'() {
    const env = site({ url: 'https://site.example/busca?q=maria' });
    env.idle();
    assert.deepEqual(env.srcs(), []);
  },
  'a withdrawal denies it and deletes its cookies'() {
    const env = site({ cookies: { _uetsid: '1', _uetvid: '2' } });
    env.idle();
    const seen = arrive(env);
    env.api.preferences(null);
    env.press('reject');
    assert.deepEqual(seen.pushed.pop(), ['consent', 'update', { ad_storage: 'denied' }]);
    assert.deepEqual([...env.jar.keys()], ['cookie_consent']);
    assert.equal(env.reloads, 1);
  },
};
