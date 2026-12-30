/* Google Analytics 4.
 * https://developers.google.com/analytics/devguides/collection/ga4/reference/events */
(function () {
	'use strict';

	var google = window.arandu.analytics.google, id = '';

	window.arandu.analytics.define('google_analytics', {
		load: function (options, at) {
			id = options.id;
			window['ga-disable-' + id] = false;
			google.open(id, at);
			google.gtag('config', id, {
				send_page_view: false, allow_google_signals: false,
				page_location: at.page.location, page_referrer: at.page.referrer
			});
		},
		consent: google.consent,
		page: function (page) {
			// The address the tag gives to what it measures by itself, from now on.
			google.gtag('set', { page_location: page.location, page_referrer: page.referrer });
			google.gtag('event', 'page_view', {
				send_to: id, page_location: page.location, page_referrer: page.referrer, page_title: page.title
			});
		},
		event: function (event) {
			var names = { sign_up: 'sign_up', contact: 'generate_lead', purchase: 'purchase' };
			var values = { send_to: id };
			if (event.currency) { values.currency = event.currency; values.value = event.value; }
			if (event.name === 'purchase') {
				values.transaction_id = event.order;
				values.items = [{ item_name: event.item, price: event.value, quantity: 1 }];
			}
			google.gtag('event', names[event.name] || event.name, values);
		},
		stop: function () {
			window['ga-disable-' + id] = true;
			google.consent({});
		}
	});
})();
