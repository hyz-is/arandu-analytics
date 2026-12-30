'use strict';

const assert = require('node:assert/strict');
const { page, calls } = require('../page.js');

const TOOLS = [{ key: 'meta_pixel', category: 'advertising', options: { id: '123456789012345' }, cookies: ['_fbp', '_fbc', 'multiFbc'] }];
const site = (given) => page(Object.assign({ tools: TOOLS, choice: 'm0.a1' }, given));

module.exports = {
  'loads only for a yes, with what it collects by itself turned off before it starts'() {
    const refused = site({ choice: 'm0.a0' });
    refused.idle();
    assert.deepEqual(refused.srcs(), []);
    assert.equal(refused.window.fbq, undefined);
    const env = site();
    env.idle();
    assert.deepEqual(env.srcs(), ['https://connect.facebook.net/en_US/fbevents.js']);
    assert.equal(env.window.fbq.disablePushState, true);
    assert.deepEqual(calls(env.window.fbq.queue), [['set', 'autoConfig', false, '123456789012345'], ['init', '123456789012345'], ['track', 'PageView']]);
    env.navigate('/planos');
    assert.deepEqual(calls(env.window.fbq.queue).slice(3), [['track', 'PageView']]);
  },
  'is told the events by its own names, with the ID the server also sends'() {
    const env = site();
    env.api.track({ name: 'sign_up', id: 's1' });
    env.api.track({ name: 'contact', id: 'c1' });
    env.api.track({ name: 'purchase', order: 'P-1', item: 'Plano', amount: 4990, currency: 'BRL' });
    env.api.track({ name: 'open_map', id: 'm1' });
    assert.deepEqual(calls(env.window.fbq.queue).slice(3), [
      ['track', 'CompleteRegistration', {}, { eventID: 's1' }],
      ['track', 'Contact', {}, { eventID: 'c1' }],
      ['track', 'Purchase', { value: 49.9, currency: 'BRL' }, { eventID: 'P-1' }],
      ['trackCustom', 'open_map', {}, { eventID: 'm1' }],
    ]);
  },
  'does not load on an address it should not read'() {
    const env = site({ url: 'https://site.example/busca?q=maria' });
    env.idle();
    assert.deepEqual(env.srcs(), []);
  },
  'a withdrawal revokes it and deletes its cookies'() {
    const env = site({ cookies: { _fbp: 'fb.1.1.1', _fbc: 'fb.1.1.x' }, local: { multiFbc: 'fb.1.1.x' } });
    env.idle();
    env.api.preferences(null);
    env.press('reject');
    assert.deepEqual(calls(env.window.fbq.queue).pop(), ['consent', 'revoke']);
    assert.equal(env.jar.has('_fbp') || env.jar.has('_fbc'), false);
    assert.equal(env.window.localStorage.getItem('multiFbc'), null);
    assert.equal(env.reloads, 1);
  },
};
