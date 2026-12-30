'use strict';

const assert = require('node:assert/strict');
const { page, calls } = require('../page.js');

const TOOLS = [{ key: 'microsoft_clarity', category: 'measurement', options: { id: 'abcdefghij' }, cookies: ['_clck', '_clsk'] }];
const site = (given) => page(Object.assign({ tools: TOOLS, choice: 'm1.a0' }, given));

module.exports = {
  'loads only for a yes, and never for advertising'() {
    const refused = site({ choice: 'm0.a1' });
    refused.idle();
    assert.deepEqual(refused.srcs(), []);
    const env = site({ choice: 'm1.a1' });
    env.idle();
    assert.deepEqual(env.srcs(), ['https://www.clarity.ms/tag/abcdefghij']);
    assert.deepEqual(calls(env.window.clarity.q), [['consentv2', { ad_Storage: 'denied', analytics_Storage: 'granted' }]]);
  },
  'is told an event by its name alone'() {
    const env = site();
    env.api.track({ name: 'purchase', order: 'P-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    assert.deepEqual(calls(env.window.clarity.q).slice(1), [['event', 'purchase']]);
  },
  'does not record a page whose address it should not read'() {
    const env = site({ url: 'https://site.example/busca?q=maria' });
    env.idle();
    assert.deepEqual(env.srcs(), []);
  },
  'a withdrawal denies it and erases its cookies'() {
    const env = site({ cookies: { _clck: '1', _clsk: '2' } });
    env.idle();
    env.api.preferences(null);
    env.press('reject');
    assert.deepEqual(calls(env.window.clarity.q).slice(1), [['consentv2', { ad_Storage: 'denied', analytics_Storage: 'denied' }], ['consent', false]]);
    assert.deepEqual([...env.jar.keys()], ['cookie_consent']);
    assert.equal(env.reloads, 1);
  },
};
