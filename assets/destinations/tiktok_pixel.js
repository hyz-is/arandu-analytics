/* The TikTok pixel.
 * https://business-api.tiktok.com/portal/docs?id=1739585702922241 */
(function () {
	'use strict';

	var SOURCE = 'https://analytics.tiktok.com/i18n/pixel/events.js';
	var METHODS = ['page', 'track', 'identify', 'instances', 'debug', 'on', 'off', 'once', 'ready', 'alias', 'group',
		'enableCookie', 'disableCookie', 'holdConsent', 'revokeConsent', 'grantConsent'];

	window.arandu.analytics.define('tiktok_pixel', {
		readsAddress: true,
		load: function (options) {
			var id = options.id, ttq = window.ttq = window.ttq || [];
			window.TiktokAnalyticsObject = 'ttq';
			function defer(queue, method) {
				queue[method] = function () { queue.push([method].concat(Array.prototype.slice.call(arguments))); };
			}
			ttq.methods = METHODS;
			ttq.setAndDefer = defer;
			METHODS.forEach(function (method) { defer(ttq, method); });
			ttq.instance = function (name) {
				var queue = ttq._i[name] || [];
				METHODS.forEach(function (method) { defer(queue, method); });
				return queue;
			};
			ttq._i = {}; ttq._i[id] = []; ttq._i[id]._u = SOURCE;
			ttq._t = {}; ttq._t[id] = Date.now();
			// Each page is told once, by this package.
			ttq._o = {}; ttq._o[id] = { historyObserver: false };
			window.arandu.analytics.script(SOURCE + '?sdkid=' + encodeURIComponent(id) + '&lib=ttq');
		},
		page: function () { window.ttq.page(); },
		event: function (event) {
			var name = { sign_up: 'CompleteRegistration', contact: 'Contact', purchase: 'Purchase' }[event.name];
			if (!name) return; // TikTok lists the events it takes, and no other
			window.ttq.track(name, event.currency ? { value: event.value, currency: event.currency } : {}, { event_id: event.id });
		},
		stop: function () { window.ttq.revokeConsent(); }
	});
})();
