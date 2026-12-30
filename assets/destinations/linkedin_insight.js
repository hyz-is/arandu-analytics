/* LinkedIn's Insight Tag, loaded the way LinkedIn's own template for tag
 * managers does: the first page is told by this package and not by the tag.
 * https://github.com/linkedin/linkedin-gtm-community-template */
(function () {
	'use strict';

	var conversions = {};

	window.arandu.analytics.define('linkedin_insight', {
		readsAddress: true,
		load: function (options) {
			conversions = options.conversions || {};
			window._linkedin_data_partner_ids = [options.id];
			window._already_called_lintrk = true;
			window.lintrk = window.lintrk || function (command, values) { window.lintrk.q.push([command, values]); };
			window.lintrk.q = window.lintrk.q || [];
			window.arandu.analytics.script('https://snap.licdn.com/li.lms-analytics/insight.min.js');
		},
		page: function (page) { window.lintrk('track', { conversion_url: page.location }); },
		event: function (event) {
			if (!conversions[event.name]) return;
			window.lintrk('track', { conversion_id: Number(conversions[event.name]), event_id: event.id });
		}
		// No page documents a way to stop it: a withdrawal deletes its cookies
		// and loads the page again without it.
	});
})();
