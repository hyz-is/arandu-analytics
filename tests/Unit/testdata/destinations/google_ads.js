'use strict';

const assert = require('node:assert/strict');
const { page, calls } = require('../page.js');

const ADS = { key: 'google_ads', category: 'advertising', options: { id: 'AW-123456789', labels: { purchase: 'PurchaseLabel', contact: 'ContactLabel' } }, cookies: ['_gcl_*', '_gac_*'] };
const GA = { key: 'google_analytics', category: 'measurement', options: { id: 'G-TEST1234' }, cookies: ['_ga'] };
const site = (given) => page(Object.assign({ tools: [ADS], choice: 'm0.a1' }, given));
const sent = (env, command) => calls(env.window.dataLayer || []).filter((call) => call[0] === command);

module.exports = {
  'loads only for a yes to advertising'() {
    const refused = site({ choice: 'm1.a0' });
    refused.idle();
    assert.deepEqual(refused.srcs(), []);
    const env = site();
    env.idle();
    assert.deepEqual(env.srcs(), ['https://www.googletagmanager.com/gtag/js?id=AW-123456789']);
    assert.deepEqual(sent(env, 'consent')[1][2], { analytics_storage: 'denied', ad_storage: 'granted', ad_user_data: 'granted', ad_personalization: 'granted' });
  },
  'a conversion goes to its label, once per transaction, and one without a label goes nowhere'() {
    const env = site();
    env.api.track({ name: 'purchase', order: 'P-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    env.api.track({ name: 'contact', id: 'c1' });
    env.api.track({ name: 'sign_up', id: 's1' });
    assert.deepEqual(sent(env, 'event'), [
      ['event', 'conversion', { send_to: 'AW-123456789/PurchaseLabel', transaction_id: 'P-1', currency: 'BRL', value: 49.9 }],
      ['event', 'conversion', { send_to: 'AW-123456789/ContactLabel', transaction_id: 'c1' }],
    ]);
  },
  'shares one Google tag with Google Analytics'() {
    const env = site({ tools: [GA, ADS], choice: 'm1.a1' });
    env.idle();
    assert.equal(env.srcs().length, 1);
    assert.deepEqual(sent(env, 'config').map((call) => call[1]), ['G-TEST1234', 'AW-123456789']);
  },
  'accepting advertising later tells the tag that is already there'() {
    const env = site({ tools: [GA, ADS], choice: 'm1.a0' });
    env.idle();
    env.api.preferences(null);
    env.question.boxes.advertising.checked = true;
    env.press('save');
    assert.equal(env.reloads, 0);
    assert.equal(sent(env, 'consent').pop()[2].ad_storage, 'granted');
    assert.equal(sent(env, 'config').length, 2);
  },
  'does not load on an address it should not read'() {
    const env = site({ url: 'https://site.example/?email=maria@x.com' });
    env.idle();
    assert.deepEqual(env.srcs(), []);
  },
};
