'use strict';

const assert = require('node:assert/strict');
const { page, calls } = require('../page.js');

const TOOLS = [{ key: 'openai_ads', category: 'advertising', options: { id: 'pixel_123456' }, cookies: ['__oppref', '__obref'] }];
const site = (given) => page(Object.assign({ tools: TOOLS, choice: 'm0.a1' }, given));

module.exports = {
  'loads only for a yes, with the consent before the pixel'() {
    const refused = site({ choice: 'm1.a0' });
    refused.idle();
    assert.deepEqual(refused.srcs(), []);
    const env = site({ url: 'https://site.example/?oppref=abc' });
    env.idle();
    assert.deepEqual(env.srcs(), ['https://bzrcdn.openai.com/sdk/oaiq.min.js']);
    assert.deepEqual(calls(env.window.oaiq.q), [
      ['consent', false], ['init', { pixelId: 'pixel_123456' }], ['consent', true], ['measure', 'page_viewed', { type: 'contents' }],
    ]);
  },
  'events carry their standard names, the value in cents and the ID'() {
    const env = site();
    env.idle();
    env.api.track({ name: 'sign_up', id: 's1' });
    env.api.track({ name: 'contact', id: 'c1' });
    env.api.track({ name: 'purchase', id: 'e1', order: 'P-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    env.api.track({ name: 'quote_requested', id: 'q1' });
    assert.deepEqual(calls(env.window.oaiq.q).slice(4), [
      ['measure', 'registration_completed', { type: 'customer_action' }, { event_id: 's1' }],
      ['measure', 'lead_created', { type: 'customer_action' }, { event_id: 'c1' }],
      ['measure', 'order_created', { type: 'contents', amount: 4990, currency: 'BRL' }, { event_id: 'e1' }],
      ['measure', 'custom', { type: 'custom' }, { event_id: 'q1', custom_event_name: 'quote_requested' }],
    ]);
  },
  'a withdrawal denies it and deletes its cookies'() {
    const env = site({ cookies: { __oppref: '1', __obref: '2' } });
    env.idle();
    env.api.preferences(null);
    env.press('reject');
    assert.deepEqual(calls(env.window.oaiq.q).pop(), ['consent', false]);
    assert.deepEqual([...env.jar.keys()], ['cookie_consent']);
    assert.equal(env.reloads, 1);
  },
};
