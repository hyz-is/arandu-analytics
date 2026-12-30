/* Microsoft Clarity.
 * https://learn.microsoft.com/en-us/clarity/setup-and-installation/clarity-api */
(function () {
	'use strict';

	window.arandu.analytics.define('microsoft_clarity', {
		readsAddress: true,
		load: function (options) {
			window.clarity = window.clarity || function () { window.clarity.q.push(arguments); };
			window.clarity.q = window.clarity.q || [];
			// Clarity measures the site here, and never advertising.
			window.clarity('consentv2', { ad_Storage: 'denied', analytics_Storage: 'granted' });
			window.arandu.analytics.script('https://www.clarity.ms/tag/' + encodeURIComponent(options.id));
		},
		// It follows a navigation without a load by itself.
		event: function (event) { window.clarity('event', event.name); },
		stop: function () {
			window.clarity('consentv2', { ad_Storage: 'denied', analytics_Storage: 'denied' });
			window.clarity('consent', false); // and erases its cookies
		}
	});
})();
