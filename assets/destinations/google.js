/* The Google tag, shared by Google Analytics and Google Ads: one file from
 * Google for both, and Consent Mode with everything denied except what was
 * accepted. https://developers.google.com/tag-platform/security/guides/consent */
(function () {
	'use strict';

	var asked = false;

	function gtag() { window.dataLayer.push(arguments); }
	function answer(choice) {
		return {
			analytics_storage: choice.measurement ? 'granted' : 'denied',
			ad_storage: choice.advertising ? 'granted' : 'denied',
			ad_user_data: choice.advertising ? 'granted' : 'denied',
			ad_personalization: choice.advertising ? 'granted' : 'denied'
		};
	}

	window.arandu.analytics.google = {
		gtag: gtag,
		// open asks for the tag once, with the choice said before anything else.
		open: function (id, at) {
			window.dataLayer = window.dataLayer || [];
			if (asked) return;
			asked = true;
			gtag('consent', 'default', answer({}));
			gtag('consent', 'update', answer(at.choice));
			gtag('set', { page_location: at.page.location, page_referrer: at.page.referrer });
			gtag('js', new Date());
			window.arandu.analytics.script('https://www.googletagmanager.com/gtag/js?id=' + encodeURIComponent(id));
		},
		consent: function (choice) { gtag('consent', 'update', answer(choice)); }
	};
})();
