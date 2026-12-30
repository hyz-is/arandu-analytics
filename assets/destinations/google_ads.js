/* Google Ads' conversions.
 * https://developers.google.com/tag-platform/devguides/conversions */
(function () {
	'use strict';

	var google = window.arandu.analytics.google, id = '', labels = {};

	window.arandu.analytics.define('google_ads', {
		readsAddress: true, // no page says the conversion's own address can be told
		load: function (options, at) {
			id = options.id;
			labels = options.labels || {};
			google.open(id, at);
			google.gtag('config', id, { send_page_view: false });
		},
		consent: google.consent,
		event: function (event) {
			if (!labels[event.name]) return;
			// The same conversion with the same transaction is counted once.
			var values = { send_to: id + '/' + labels[event.name], transaction_id: event.order || event.id };
			if (event.currency) { values.currency = event.currency; values.value = event.value; }
			google.gtag('event', 'conversion', values);
		},
		stop: function () { google.consent({}); }
	});
})();
