'use strict';

const assert = require('node:assert/strict');
const { page, calls } = require('../page.js');

const ID = 'C4ABCDEFGHIJKLMNOPQR';
const TOOLS = [{ key: 'tiktok_pixel', category: 'advertising', options: { id: ID }, cookies: ['_ttp', 'ttcsid', 'ttcsid_*', 'ttclid'] }];
const site = (given) => page(Object.assign({ tools: TOOLS, choice: 'm0.a1' }, given));

module.exports = {
  'loads only for a yes, and tells each page itself'() {
    const refused = site({ choice: 'm1.a0' });
    refused.idle();
    assert.deepEqual(refused.srcs(), []);
    const env = site();
    env.idle();
    assert.deepEqual(env.srcs(), ['https://analytics.tiktok.com/i18n/pixel/events.js?sdkid=' + ID + '&lib=ttq']);
    assert.equal(env.window.ttq._o[ID].historyObserver, false);
    assert.equal(env.window.TiktokAnalyticsObject, 'ttq');
    env.navigate('/planos');
    assert.deepEqual(calls(env.window.ttq), [['page'], ['page']]);
  },
  'is told the events it lists, with their ID, and no other'() {
    const env = site();
    env.api.track({ name: 'sign_up', id: 's1' });
    env.api.track({ name: 'contact', id: 'c1' });
    env.api.track({ name: 'purchase', order: 'P-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    env.api.track({ name: 'open_map', id: 'm1' });
    assert.deepEqual(calls(env.window.ttq).slice(1), [
      ['track', 'CompleteRegistration', {}, { event_id: 's1' }],
      ['track', 'Contact', {}, { event_id: 'c1' }],
      ['track', 'Purchase', { value: 49.9, currency: 'BRL' }, { event_id: 'P-1' }],
    ]);
  },
  'does not load on an address it should not read'() {
    const env = site({ url: 'https://site.example/busca?q=maria' });
    env.idle();
    assert.deepEqual(env.srcs(), []);
  },
  'a withdrawal revokes it and deletes its cookies'() {
    const env = site({ cookies: { _ttp: '1', ttcsid: '2', ttcsid_C4: '3', ttclid: '4' } });
    env.idle();
    env.api.preferences(null);
    env.press('reject');
    assert.deepEqual(calls(env.window.ttq).pop(), ['revokeConsent']);
    assert.deepEqual([...env.jar.keys()], ['cookie_consent']);
    assert.equal(env.reloads, 1);
  },
};
