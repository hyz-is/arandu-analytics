'use strict';

const assert = require('node:assert/strict');
const { page, calls } = require('../page.js');

const TOOLS = [{ key: 'linkedin_insight', category: 'advertising', options: { id: '123456', conversions: { contact: '7890123' } }, cookies: ['li_fat_id', 'ln_or'] }];
const site = (given) => page(Object.assign({ tools: TOOLS, choice: 'm0.a1' }, given));

module.exports = {
  'loads only for a yes, and does not tell the first page by itself'() {
    const refused = site({ choice: 'm1.a0' });
    refused.idle();
    assert.deepEqual(refused.srcs(), []);
    const env = site();
    env.idle();
    assert.deepEqual(env.srcs(), ['https://snap.licdn.com/li.lms-analytics/insight.min.js']);
    assert.deepEqual(Array.from(env.window._linkedin_data_partner_ids), ['123456']);
    assert.equal(env.window._already_called_lintrk, true);
    env.navigate('/planos');
    assert.deepEqual(calls(env.window.lintrk.q), [['track', { conversion_url: 'https://site.example/' }], ['track', { conversion_url: 'https://site.example/planos' }]]);
  },
  'an event is its conversion, and one without a conversion goes nowhere'() {
    const env = site();
    env.api.track({ name: 'contact', id: 'c1' });
    env.api.track({ name: 'sign_up', id: 's1' });
    assert.deepEqual(calls(env.window.lintrk.q).slice(1), [['track', { conversion_id: 7890123, event_id: 'c1' }]]);
  },
  'does not load on an address it should not read'() {
    const env = site({ url: 'https://site.example/busca?q=maria' });
    env.idle();
    assert.deepEqual(env.srcs(), []);
  },
  'a withdrawal deletes its cookies and loads the page without it'() {
    const env = site({ cookies: { li_fat_id: '1', ln_or: '2' } });
    env.idle();
    env.api.preferences(null);
    env.press('reject');
    assert.deepEqual([...env.jar.keys()], ['cookie_consent']);
    assert.equal(env.reloads, 1);
  },
};
