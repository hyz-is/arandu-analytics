'use strict';

const assert = require('node:assert/strict');
const { page, calls } = require('../page.js');

const TOOLS = [{ key: 'contentsquare', category: 'measurement', options: { id: 'abcdef1234567' }, cookies: ['_cs_id', '_cs_s', '_cs_optout'] }];
const site = (given) => page(Object.assign({ tools: TOOLS, choice: 'm1.a0' }, given));

module.exports = {
  'loads only for a yes, with the clean address told before the tag'() {
    const refused = site({ choice: 'm0.a1' });
    refused.idle();
    assert.deepEqual(refused.srcs(), []);
    const env = site({ url: 'https://site.example/busca?q=maria&categoria=saude' });
    env.idle();
    assert.deepEqual(env.srcs(), ['https://t.contentsquare.net/uxa/abcdef1234567.js']);
    const told = calls(env.window._uxa);
    assert.deepEqual(told, [['setPath', '/busca', { lifespan: 'onNextPageviewOnly' }], ['setQuery', '?categoria=saude'], ['referrer:removeQueryString']]);
    assert.ok(!JSON.stringify(told).includes('maria'));
  },
  'each later page is told once, clean'() {
    const env = site();
    env.idle();
    env.navigate('/busca?q=maria');
    assert.deepEqual(calls(env.window._uxa).slice(3), [['setQuery', ''], ['referrer:removeQueryString'], ['trackPageview', '/busca']]);
  },
  'a purchase is an event and a transaction, and the others an event'() {
    const env = site();
    env.idle();
    env.api.track({ name: 'contact', id: 'c1' });
    env.api.track({ name: 'purchase', order: 'P-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    assert.deepEqual(calls(env.window._uxa).slice(3), [
      ['trackPageEvent', 'contact'], ['trackPageEvent', 'purchase'],
      ['ec:transaction:create', { id: 'P-1', revenue: '49.9', currency: 'BRL' }], ['ec:transaction:send'],
    ]);
  },
  'a withdrawal opts out and deletes its cookies, and a later yes starts again'() {
    const env = site({ cookies: { _cs_id: '1', _cs_s: '2' } });
    env.idle();
    env.api.preferences(null);
    env.press('reject');
    assert.deepEqual(calls(env.window._uxa).pop(), ['optout']);
    assert.deepEqual([...env.jar.keys()], ['cookie_consent']);
    assert.equal(env.reloads, 1);
    const back = site({ cookies: { _cs_optout: '1' } });
    back.idle();
    assert.deepEqual([...back.jar.keys()], ['cookie_consent']);
  },
};
