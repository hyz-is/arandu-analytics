/* The Meta pixel.
 * https://developers.facebook.com/docs/meta-pixel/reference */
(function () {
	'use strict';

	window.arandu.analytics.define('meta_pixel', {
		readsAddress: true,
		load: function (options) {
			var fbq = window.fbq = function () {
				if (fbq.callMethod) fbq.callMethod.apply(fbq, arguments);
				else fbq.queue.push(arguments);
			};
			window._fbq = window._fbq || fbq;
			fbq.push = fbq;
			fbq.loaded = true;
			fbq.version = '2.0';
			fbq.queue = [];
			// Each page is told once, by this package.
			fbq.disablePushState = true;
			// Before init: no clicks on buttons and no data of the page is
			// collected by itself.
			fbq('set', 'autoConfig', false, options.id);
			fbq('init', options.id);
			window.arandu.analytics.script('https://connect.facebook.net/en_US/fbevents.js');
		},
		page: function () { window.fbq('track', 'PageView'); },
		event: function (event) {
			var names = { sign_up: 'CompleteRegistration', contact: 'Contact', purchase: 'Purchase' };
			var values = event.currency ? { value: event.value, currency: event.currency } : {};
			// The conversions API sends the same ID, and Meta counts one.
			window.fbq(names[event.name] ? 'track' : 'trackCustom', names[event.name] || event.name, values, { eventID: event.id });
		},
		stop: function () { window.fbq('consent', 'revoke'); }
	});
})();
