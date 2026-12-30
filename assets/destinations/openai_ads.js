/* The measurement pixel of the advertisements in ChatGPT.
 * https://developers.openai.com/ads/measurement-pixel */
(function () {
	'use strict';

	var NAMES = { sign_up: 'registration_completed', contact: 'lead_created', purchase: 'order_created' };

	window.arandu.analytics.define('openai_ads', {
		// It sends the site's origin, and never the page's address.
		load: function (options) {
			var oaiq = window.oaiq = window.oaiq || function () { oaiq.q.push(arguments); };
			oaiq.q = oaiq.q || [];
			oaiq('consent', false);
			oaiq('init', { pixelId: options.id });
			oaiq('consent', true);
			window.arandu.analytics.script('https://bzrcdn.openai.com/sdk/oaiq.min.js');
		},
		page: function () { window.oaiq('measure', 'page_viewed', { type: 'contents' }); },
		event: function (event) {
			var standard = NAMES[event.name], options = { event_id: event.id };
			var data = { type: event.name === 'purchase' ? 'contents' : standard ? 'customer_action' : 'custom' };
			if (event.currency) { data.amount = event.amount; data.currency = event.currency; }
			if (!standard) options.custom_event_name = event.name;
			window.oaiq('measure', standard || 'custom', data, options);
		},
		stop: function () { window.oaiq('consent', false); }
	});
})();
