/* Contentsquare, which is what Hotjar became.
 * https://docs.contentsquare.com/en/web/command-reference/ */
(function () {
	'use strict';

	function tell() { window._uxa.push(Array.prototype.slice.call(arguments)); }

	window.arandu.analytics.define('contentsquare', {
		// It takes the address it is told, and never reads the page's own.
		load: function (options, at) {
			window._uxa = window._uxa || [];
			window.arandu.analytics.forget(['_cs_optout']); // from an earlier refusal
			tell('setPath', at.page.path, { lifespan: 'onNextPageviewOnly' });
			tell('setQuery', at.page.query);
			tell('referrer:removeQueryString');
			window.arandu.analytics.script('https://t.contentsquare.net/uxa/' + encodeURIComponent(options.id) + '.js');
		},
		page: function (page, first) {
			if (first) return; // the tag tells the page it is loaded on
			tell('setQuery', page.query);
			tell('referrer:removeQueryString');
			tell('trackPageview', page.path);
		},
		event: function (event) {
			tell('trackPageEvent', event.name);
			if (event.name !== 'purchase') return;
			tell('ec:transaction:create', { id: event.order, revenue: String(event.value), currency: event.currency });
			tell('ec:transaction:send');
		},
		stop: function () { tell('optout'); }
	});
})();
