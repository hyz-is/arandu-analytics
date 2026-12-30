/* Microsoft Advertising's Universal Event Tracking.
 * https://learn.microsoft.com/en-us/advertising/msa-help/hlp_ba_conc_uet_consent */
(function () {
	'use strict';

	var NAMES = { sign_up: 'sign_up', contact: 'generate_lead', purchase: 'purchase' };

	window.arandu.analytics.define('microsoft_uet', {
		readsAddress: true,
		load: function (options) {
			window.uetq = window.uetq || [];
			window.uetq.push('consent', 'default', { ad_storage: 'denied' });
			window.uetq.push('consent', 'update', { ad_storage: 'granted' });
			window.arandu.analytics.script('https://bat.bing.com/bat.js', function () {
				if (typeof window.UET !== 'function') return;
				var given = { ti: options.id, enableAutoSpaTracking: false, enableAutoConsent: false, q: window.uetq };
				window.uetq = new window.UET(given);
				window.uetq.push('pageLoad');
			});
		},
		// The first page is the pageLoad above.
		page: function (page, first) {
			if (!first) window.uetq.push('event', 'page_view', { page_path: page.path });
		},
		event: function (event) {
			var values = {};
			if (event.currency) { values.revenue_value = event.value; values.currency = event.currency; }
			if (event.order) values.transaction_id = event.order;
			window.uetq.push('event', NAMES[event.name] || event.name, values);
		},
		stop: function () { window.uetq.push('consent', 'update', { ad_storage: 'denied' }); }
	});
})();
