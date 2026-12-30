'use strict';

const assert = require('node:assert/strict');
const { page, calls } = require('../page.js');

const TOOLS = [{ key: 'google_analytics', category: 'measurement', options: { id: 'G-TEST1234' }, cookies: ['_ga', '_ga_*'] }];
const site = (given) => page(Object.assign({ tools: TOOLS, choice: 'm1.a0' }, given));
const sent = (env, command) => calls(env.window.dataLayer || []).filter((call) => call[0] === command);

module.exports = {
  'loads from Google only after a yes, with advertising denied'() {
    const env = site({ choice: undefined });
    env.idle();
    assert.deepEqual(env.srcs(), []);
    assert.equal(env.window.dataLayer, undefined);
    env.press('accept');
    assert.deepEqual(env.srcs(), ['https://www.googletagmanager.com/gtag/js?id=G-TEST1234']);
    const [first, second] = calls(env.window.dataLayer);
    assert.deepEqual(first, ['consent', 'default', { analytics_storage: 'denied', ad_storage: 'denied', ad_user_data: 'denied', ad_personalization: 'denied' }]);
    assert.deepEqual(second, ['consent', 'update', { analytics_storage: 'granted', ad_storage: 'denied', ad_user_data: 'denied', ad_personalization: 'denied' }]);
  },
  'is told the clean address, once per page'() {
    const env = site({ url: 'https://site.example/busca?q=maria&utm_source=google' });
    env.idle();
    assert.deepEqual(sent(env, 'config'), [['config', 'G-TEST1234', { send_page_view: false, allow_google_signals: false, page_location: 'https://site.example/busca?utm_source=google', page_referrer: '' }]]);
    env.navigate('/planos');
    assert.deepEqual(sent(env, 'event').map((call) => call[2].page_location), ['https://site.example/busca?utm_source=google', 'https://site.example/planos']);
    assert.equal(sent(env, 'event')[1][2].page_referrer, 'https://site.example/busca?utm_source=google');
    assert.equal(JSON.stringify(calls(env.window.dataLayer)).includes('maria'), false);
  },
  'is told the events by its own names'() {
    const env = site();
    env.api.track({ name: 'sign_up', id: 's' });
    env.api.track({ name: 'contact', id: 'c' });
    env.api.track({ name: 'purchase', order: 'P-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    env.api.track({ name: 'open_map', id: 'm' });
    assert.deepEqual(sent(env, 'event').slice(1), [
      ['event', 'sign_up', { send_to: 'G-TEST1234' }],
      ['event', 'generate_lead', { send_to: 'G-TEST1234' }],
      ['event', 'purchase', { send_to: 'G-TEST1234', currency: 'BRL', value: 49.9, transaction_id: 'P-1', items: [{ item_name: 'Plano', price: 49.9, quantity: 1 }] }],
      ['event', 'open_map', { send_to: 'G-TEST1234' }],
    ]);
  },
  'a withdrawal disables it, denies the storage and deletes its cookies'() {
    const env = site({ cookies: { _ga: '1', _ga_TEST1234: '2', _gat: 'other' } });
    env.idle();
    env.api.preferences(null);
    env.press('reject');
    assert.equal(env.window['ga-disable-G-TEST1234'], true);
    assert.deepEqual(sent(env, 'consent').pop()[2], { analytics_storage: 'denied', ad_storage: 'denied', ad_user_data: 'denied', ad_personalization: 'denied' });
    assert.equal(env.jar.has('_ga') || env.jar.has('_ga_TEST1234'), false);
    assert.equal(env.reloads, 1);
  },
};
