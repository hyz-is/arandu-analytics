/*
 * analytics.js -- decides whether a tool may run on this page, and tells the
 * ones that run what happened. Served by github.com/hyz-is/arandu-analytics.
 *
 * Nothing in this file calls a third party. Each tool's own part comes after it,
 * in assets/destinations, and is asked to load only when
 *
 *   - the visitor accepted its category, for the list of tools that is on;
 *   - the page is not in the private area;
 *   - and, for a tool that reads the address by itself and cannot be told a
 *     clean one, the address carries nothing it should not be told.
 *
 * No inline script, no eval and no style attribute: the page keeps
 * script-src 'self' plus the origins the server's Headers added.
 */
(function () {
	'use strict';

	var root = window.arandu = window.arandu || {};
	if (root.analytics) return; // a swap that brings the tag back runs it again

	var STORE = 'arandu-analytics';
	var EVENT_COOKIE = 'analytics_event_';
	var DAY = 86400000;

	var adapters = {};
	var settings = null;
	var active = false;      // whether the accepted tools were asked for
	var loaded = {};         // tool key -> true, on this document
	var shown = {};          // tool key -> the last address it was told
	var early = [];          // events from before the choice, in memory alone
	var previous = null;     // the address before a navigation without a load
	var moved = false;
	var openers = [];

	/* ---- the address ------------------------------------------------------
	 * The same rules as address.go. */

	var ADVERTISING = /^(utm_[a-z_]+|gclid|gbraid|wbraid|dclid|gclsrc|gad_[a-z]+|srsltid|_gl|fbclid|msclkid|ttclid|li_fat_id|oppref)$/;
	var PAGE = /^(page|pagina)$/;
	var EMAIL = /[^\s@/?&=]+@[^\s@/?&=]+\.[^\s@/?&=]+/;
	var CPF = /\d{3}\.\d{3}\.\d{3}-?\d{2}/;
	var LONG_NUMBER = /(^|[^0-9A-Za-z])\d{10,13}([^0-9A-Za-z]|$)/;

	function personal(text) {
		return EMAIL.test(text) || CPF.test(text) || LONG_NUMBER.test(text) ||
			/^\d{10,13}$/.test(text.replace(/[\s().+-]/g, ''));
	}
	function decoded(text, plus) {
		try { return decodeURIComponent(plus ? text.replace(/\+/g, ' ') : text); } catch (e) { return null; }
	}
	function parameterAllowed(name, value) {
		if (ADVERTISING.test(name)) return !EMAIL.test(value) && !CPF.test(value);
		if (PAGE.test(name) || (settings.parameters || []).indexOf(name) >= 0) return !personal(value);
		return false;
	}
	function under(path, prefix) {
		prefix = prefix.replace(/\/$/, '');
		return path === prefix || path.indexOf(prefix + '/') === 0;
	}
	function isPrivate(path) {
		function covers(prefix) { return under(path, prefix); }
		return !(settings.public || []).some(covers) && (settings.private || []).some(covers);
	}

	// inspect is an address as a tool may be told it, and whether anything had
	// to be taken out.
	function inspect(href) {
		var url = new URL(href, location.href), clean = !url.username && !url.password;
		var hash = decoded(url.hash.slice(1), false);
		if (hash === null || !/^[\w.:-]{0,64}$/.test(hash) || personal(hash)) clean = false;
		var path = url.pathname.split('/').map(function (segment) {
			var text = decoded(segment, false);
			if (text !== null && !personal(text)) return segment;
			clean = false;
			return '-';
		}).join('/');
		var kept = url.search.slice(1).split('&').filter(function (pair) {
			if (!pair) return false;
			var at = pair.indexOf('=');
			var name = decoded(at < 0 ? pair : pair.slice(0, at), true);
			var value = decoded(at < 0 ? '' : pair.slice(at + 1), true);
			if (name !== null && value !== null && parameterAllowed(name, value)) return true;
			clean = false;
			return false;
		}).join('&');
		return {
			path: path, query: kept ? '?' + kept : '', clean: clean, hidden: isPrivate(url.pathname),
			location: url.origin + path + (kept ? '?' + kept : '')
		};
	}

	// referrer is where the visitor came from. An address of this site follows
	// the site's rules; another site's is told without its query.
	function referrer() {
		var from = previous || document.referrer;
		if (!from) return { location: '', clean: true };
		var url;
		try { url = new URL(from); } catch (e) { return { location: '', clean: false }; }
		if (url.origin === location.origin) return inspect(from);
		var bad = personal(decoded(url.pathname, false) || '@') || personal(decoded(url.search, true) || '');
		return { location: bad ? url.origin + '/' : url.origin + url.pathname, clean: !bad };
	}

	function here() {
		var page = inspect(location.href), from = referrer();
		page.referrer = from.location;
		page.clean = page.clean && from.clean;
		page.title = personal(document.title) ? '' : document.title;
		return page;
	}

	/* ---- the choice -------------------------------------------------------- */

	function cookies() { return document.cookie ? document.cookie.split('; ') : []; }

	function choice() {
		if (!settings) return null;
		var name = settings.cookie + '=', all = cookies();
		for (var i = 0; i < all.length; i++) {
			if (all[i].indexOf(name) !== 0) continue;
			var parts = all[i].slice(name.length).split('.');
			if (parts.length !== 3 || parts[0] !== settings.version) return null;
			if (!/^m[01]$/.test(parts[1]) || !/^a[01]$/.test(parts[2])) return null;
			return { measurement: parts[1] === 'm1', advertising: parts[2] === 'a1' };
		}
		return null;
	}
	function writeCookie(text) {
		document.cookie = text + '; Path=/; SameSite=Lax' + (location.protocol === 'https:' ? '; Secure' : '');
	}
	function accepted(decision) {
		return !!decision && settings.tools.some(function (tool) { return decision[tool.category]; });
	}

	// forget deletes what a refused tool left in the browser: its cookies, on
	// this host and on its parents, and its entries in the storage.
	function forget(tool) {
		function its(name) {
			return (tool.cookies || []).some(function (pattern) {
				return pattern.slice(-1) === '*' ? name.indexOf(pattern.slice(0, -1)) === 0 : name === pattern;
			});
		}
		var labels = location.hostname.split('.'), domains = [''];
		for (var i = 0; i < labels.length - 1; i++) domains.push('; Domain=' + labels.slice(i).join('.'));
		cookies().forEach(function (pair) {
			var name = pair.split('=')[0];
			if (!its(name)) return;
			domains.forEach(function (domain) { document.cookie = name + '=; Max-Age=0; Path=/' + domain; });
		});
		['localStorage', 'sessionStorage'].forEach(function (area) {
			try {
				Object.keys(window[area]).filter(its).forEach(function (name) { window[area].removeItem(name); });
			} catch (e) { /* the browser gives no storage */ }
		});
	}

	// decide records a choice and makes it true at once. A tool that already
	// runs cannot be unloaded, so a refusal tells it to stop, deletes what it
	// wrote and loads the page again without it.
	function decide(decision) {
		writeCookie(settings.cookie + '=' + settings.version + '.' + (decision.measurement ? 'm1' : 'm0') + '.' +
			(decision.advertising ? 'a1' : 'a0') + '; Max-Age=' + String(settings.days * 86400));
		var again = false;
		settings.tools.forEach(function (tool) {
			if (decision[tool.category]) return;
			if (loaded[tool.key]) {
				again = true;
				attempt(tool.key, 'stop');
			}
			forget(tool);
		});
		if (!accepted(decision)) { early = []; save(null); }
		// The policy of a document is the one it was loaded with. The private
		// area's does not let a tool in, whatever page a swap put on it since.
		if (again || (closed && accepted(decision) && !here().hidden)) { location.reload(); return; }
		if (!accepted(decision)) return;
		early.splice(0).forEach(queue);
		activate();
	}

	/* ---- loading ----------------------------------------------------------- */

	// attempt calls one tool's part. A tool that throws is that tool's problem:
	// the page and the other tools go on.
	function attempt(key, method, first, second) {
		var adapter = adapters[key];
		if (!adapter || typeof adapter[method] !== 'function') return;
		try { adapter[method](first, second); } catch (e) {
			if (window.console && console.error) console.error('arandu.analytics: ' + key + ' ' + method + ': ' + e);
		}
	}

	// activate loads the accepted tools this page allows, tells them the page,
	// and hands over the events that were waiting for them.
	function activate() {
		var decision = choice();
		if (!accepted(decision)) return;
		active = true;
		var page = here();
		if (page.hidden || closed) return;
		settings.tools.forEach(function (tool) {
			var adapter = adapters[tool.key];
			if (!adapter || !decision[tool.category]) return;
			if (!loaded[tool.key]) {
				if (adapter.readsAddress && !page.clean) return;
				loaded[tool.key] = true;
				attempt(tool.key, 'load', tool.options || {}, { choice: decision, page: page });
				shown[tool.key] = page.location;
				attempt(tool.key, 'page', page, true);
				return;
			}
			attempt(tool.key, 'consent', decision);
			if (shown[tool.key] !== page.location) {
				shown[tool.key] = page.location;
				attempt(tool.key, 'page', page, false);
			}
		});
		deliver();
	}

	// later runs fn once: at the visitor's first gesture, or when the page has
	// loaded and the browser is idle. The tools never compete with the page.
	function later(fn) {
		var gestures = ['pointerdown', 'keydown', 'scroll', 'touchstart'], done = false;
		function run() {
			if (done) return;
			done = true;
			gestures.forEach(function (name) { window.removeEventListener(name, run, true); });
			fn();
		}
		gestures.forEach(function (name) { window.addEventListener(name, run, { capture: true, passive: true }); });
		function idle() {
			if (window.requestIdleCallback) window.requestIdleCallback(run, { timeout: 4000 });
			else setTimeout(run, 2000);
		}
		if (document.readyState === 'complete') setTimeout(idle, 1000);
		else window.addEventListener('load', function () { setTimeout(idle, 1000); }, { once: true });
	}

	/* ---- events ------------------------------------------------------------
	 * An event waits in this tab's storage until each accepted tool was told of
	 * it, so one that happens in the private area, or on a page a tool may not
	 * read, is told on the next page where it can. */

	function stored() {
		try {
			var state = JSON.parse(window.sessionStorage.getItem(STORE) || 'null');
			if (state && Array.isArray(state.waiting) && Array.isArray(state.done)) return state;
		} catch (e) { /* no storage, or not ours */ }
		return { waiting: [], done: [] };
	}
	var memory = null; // stands in for a browser that gives no storage
	function state() { return memory || stored(); }
	function save(next) {
		try {
			if (next) window.sessionStorage.setItem(STORE, JSON.stringify(next));
			else window.sessionStorage.removeItem(STORE);
			memory = null;
		} catch (e) { memory = next; }
	}

	function decimals(currency) {
		return new Intl.NumberFormat('en', { style: 'currency', currency: currency }).resolvedOptions().maximumFractionDigits;
	}
	function randomID() {
		return Array.prototype.map.call(crypto.getRandomValues(new Uint8Array(16)), function (byte) {
			return (byte + 256).toString(16).slice(1);
		}).join('');
	}

	var NAME = /^[a-z]([a-z0-9_]{0,38}[a-z0-9])?$/;
	var RESERVED = /^(ga_|google_|firebase_)|^(page_view|session_start|first_visit|user_engagement|conversion)$/;
	var IDENTIFIER = /^[A-Za-z0-9][A-Za-z0-9_.-]{0,63}$/;

	// normal is the event with only the fields that exist, or null with the
	// reason in the console. It is the same check as Event.Validate.
	function normal(given) {
		var event = {
			name: String(given.name || ''), id: String(given.id || given.order || '') || randomID(), order: String(given.order || ''),
			item: String(given.item || ''), currency: String(given.currency || ''), amount: Number(given.amount || 0)
		};
		var wrong = '';
		if (!NAME.test(event.name) || RESERVED.test(event.name)) wrong = 'name';
		else if (!IDENTIFIER.test(event.id) || CPF.test(event.id)) wrong = 'id';
		else if (event.order && (!IDENTIFIER.test(event.order) || CPF.test(event.order))) wrong = 'order';
		else if (!isFinite(event.amount) || event.amount < 0 || event.amount % 1 !== 0) wrong = 'amount';
		else if (event.currency ? !/^[A-Z]{3}$/.test(event.currency) : event.amount > 0) wrong = 'currency';
		else if (event.item.length > 100 || personal(event.item)) wrong = 'item';
		else if (event.name === 'purchase' && !(event.currency && event.order && event.item)) wrong = 'purchase';
		if (wrong) {
			if (window.console && console.error) console.error('arandu.analytics: event refused, see ' + wrong);
			return null;
		}
		if (event.currency) event.value = event.amount / Math.pow(10, decimals(event.currency));
		return event;
	}

	function queue(event) {
		var decision = choice(), now = Date.now(), all = state();
		if (all.done.indexOf(event.id) >= 0) return;
		var to = settings.tools.filter(function (tool) {
			var adapter = adapters[tool.key];
			return decision[tool.category] && adapter && typeof adapter.event === 'function';
		}).map(function (tool) { return tool.key; });
		all.done = all.done.concat(event.id).slice(-50);
		all.waiting = all.waiting.concat({ event: event, to: to, at: now }).slice(-20);
		save(all);
	}

	function deliver() {
		var all = state(), decision = choice(), now = Date.now();
		if (!all.waiting.length || !accepted(decision)) return;
		var category = {};
		settings.tools.forEach(function (tool) { category[tool.key] = tool.category; });
		var ready = [];
		all.waiting = all.waiting.filter(function (entry) {
			entry.to = entry.to.filter(function (key) {
				if (!decision[category[key]]) return false;
				if (!loaded[key]) return true;
				ready.push([key, entry.event]);
				return false;
			});
			return entry.to.length > 0 && now - entry.at < DAY;
		});
		save(all); // before the calls, so none is told twice
		ready.forEach(function (call) { attempt(call[0], 'event', call[1]); });
	}

	// track is the page's own way to tell an event. It answers with the event's
	// ID, or '' for one that was refused or that nobody may be told.
	function track(given) {
		var event = settings && normal(given || {});
		if (!event) return '';
		var decision = choice();
		if (!decision) {
			// The question is on screen. Kept in memory: if the answer is yes, on
			// this page, it is told; otherwise it never existed.
			early = early.concat(event).slice(-20);
			return event.id;
		}
		if (!accepted(decision)) return '';
		queue(event);
		activate();
		return event.id;
	}

	// collect reads the events the server left in a cookie (Track), and deletes
	// them.
	function collect() {
		var found = [];
		cookies().forEach(function (pair) {
			if (pair.indexOf(EVENT_COOKIE) !== 0) return;
			var at = pair.indexOf('=');
			writeCookie(pair.slice(0, at) + '=; Max-Age=0');
			try {
				var text = atob(pair.slice(at + 1).replace(/-/g, '+').replace(/_/g, '/'));
				found.push(JSON.parse(decodeURIComponent(Array.prototype.map.call(text, function (c) {
					return '%' + (c.charCodeAt(0) + 256).toString(16).slice(1);
				}).join(''))));
			} catch (e) { /* not one of ours */ }
		});
		if (!accepted(choice())) return;
		found.map(normal).filter(Boolean).forEach(queue);
		if (found.length) activate();
	}

	/* ---- navigation without a load (YPY) ------------------------------------ */

	var closed = false; // this document was loaded in the private area

	// loadedAt is the path this document was loaded from, which is no longer
	// the one on screen after a navigation without a load.
	function loadedAt() {
		var entry = window.performance && performance.getEntriesByType && performance.getEntriesByType('navigation')[0];
		try { return new URL(entry.name).pathname; } catch (e) { return location.pathname; }
	}

	// separate reports whether the next address needs a document of its own: to
	// leave the tools behind before the private area, to get the policy that
	// lets them in after it, or because a loaded tool would read an address it
	// should not.
	function separate(href) {
		if (!settings || !accepted(choice())) return false;
		var url = new URL(href, location.href);
		if (url.origin !== location.origin) return false;
		var next = inspect(url.href);
		if (next.hidden) return Object.keys(loaded).length > 0;
		if (closed) return true;
		return !next.clean && Object.keys(loaded).some(function (key) { return adapters[key].readsAddress; });
	}
	function go(event, href) {
		event.preventDefault();
		location.assign(href);
	}
	document.addEventListener('ypy:before:request', function (event) {
		var context = event.detail && event.detail.ctx, request = context && context.request;
		if (!request || String(request.method).toUpperCase() !== 'GET') return;
		if (!request.headers || request.headers['YPY-Boosted'] !== 'true') return;
		if (separate(request.action)) go(event, request.action + (request.anchor ? '#' + request.anchor : ''));
	});
	// Whatever else changes the address: a form that answered with another
	// page, a filter that writes itself in the query.
	document.addEventListener('ypy:before:history:update', function (event) {
		var history = event.detail && event.detail.history;
		if (!history || !history.path) return;
		if (separate(history.path)) { go(event, history.path); return; }
		previous = location.href;
		moved = true;
	});
	document.addEventListener('ypy:before:history:restore', function (event) {
		if (separate(location.href)) { event.preventDefault(); location.reload(); return; }
		moved = true;
	});
	document.addEventListener('ypy:finally:request', function () {
		collect();
		if (!moved) return;
		moved = false;
		if (active) activate();
	});

	/* ---- the question ------------------------------------------------------- */

	function start(props) {
		var first = !settings;
		settings = props;
		if (first) closed = isPrivate(loadedAt());
		var decision = choice();
		collect();
		if (!decision || !first) return;
		settings.tools.forEach(function (tool) { if (!decision[tool.category]) forget(tool); });
		if (accepted(decision)) later(activate);
	}

	function question(ctx) {
		var element = ctx.element;
		function button(name) { return element.querySelector('[data-consent="' + name + '"]'); }
		function box(category) { return element.querySelector('input[data-category="' + category + '"]'); }
		function configuring(on) {
			element.querySelector('[data-consent-part="options"]').hidden = !on;
			button('save').hidden = !on;
			button('configure').hidden = on;
		}
		function open(options) {
			var decision = choice() || {};
			['measurement', 'advertising'].forEach(function (category) {
				if (box(category)) box(category).checked = !!decision[category];
			});
			configuring(options);
			element.hidden = false;
			if (options) (box('measurement') || box('advertising')).focus();
		}
		function answer(decision) {
			element.hidden = true;
			if (ctx.opener && document.contains(ctx.opener)) ctx.opener.focus();
			ctx.opener = null;
			decide(decision);
		}
		ctx.click = function (event) {
			var pressed = event.target.closest ? event.target.closest('[data-consent]') : null;
			if (!pressed) return;
			switch (pressed.getAttribute('data-consent')) {
			case 'accept': answer({ measurement: !!box('measurement'), advertising: !!box('advertising') }); break;
			case 'reject': answer({ measurement: false, advertising: false }); break;
			case 'configure': open(true); break;
			case 'save':
				answer({
					measurement: !!(box('measurement') && box('measurement').checked),
					advertising: !!(box('advertising') && box('advertising').checked)
				});
			}
		};
		ctx.open = function (opener) { ctx.opener = opener || null; open(true); };
		element.addEventListener('click', ctx.click);
		openers.push(ctx.open);
		start(ctx.props);
		// Nothing runs in the private area, so there is nothing to ask there.
		if (!choice() && !isPrivate(location.pathname)) open(false);
	}

	root.analytics = {
		// define registers one tool's part: load(options, {choice, page}),
		// page(page, first), event(event), consent(choice), stop(), and
		// readsAddress for a tool that cannot be told a clean address.
		// The first one stands: a navigation without a load runs this file again,
		// and the tool that is loaded has its settings in the first.
		define: function (key, adapter) { if (!adapters[key]) adapters[key] = adapter; },
		// script asks for a tool's own file, from the origin its policy allows.
		script: function (src, done) {
			var tag = document.createElement('script');
			tag.async = true;
			tag.src = src;
			if (done) tag.addEventListener('load', done);
			document.head.appendChild(tag);
		},
		// forget deletes cookies by name, on this host and on its parents.
		forget: function (names) { forget({ cookies: names }); },
		track: track,
		preferences: function (opener) { openers.forEach(function (open) { open(opener); }); },
		choice: function () { var decision = choice(); return decision ? { measurement: decision.measurement, advertising: decision.advertising } : null; }
	};

	function fields(element) {
		return {
			name: element.getAttribute('data-event'), id: element.getAttribute('data-event-id'),
			amount: element.getAttribute('data-event-amount'), currency: element.getAttribute('data-event-currency'),
			order: element.getAttribute('data-event-order'), item: element.getAttribute('data-event-item')
		};
	}

	function register() {
		var ui = window.arandu.ui;
		if (!ui || !ui.define) return false;
		ui.define('analytics-consent', {
			mounted: question,
			destroyed: function (ctx) {
				ctx.element.removeEventListener('click', ctx.click);
				openers = openers.filter(function (open) { return open !== ctx.open; });
			}
		});
		// An event drawn in the page may be mounted before the question is.
		ui.define('analytics-event', { mounted: function (ctx) {
			if (settings) track(ctx.props); else setTimeout(function () { track(ctx.props); }, 0);
		} });
		ui.action('analytics-event', function (event, element) { track(fields(element)); });
		ui.action('cookie-preferences', function (event, element) {
			if (element.tagName === 'A') event.preventDefault();
			root.analytics.preferences(element);
		});
		return true;
	}

	// begin is the last line of the file, after every tool's part: the question
	// is mounted the moment it is defined, and an event the server left would
	// find no tool to go to.
	root.analytics.begin = function () {
		root.analytics.begin = function () {}; // the file runs again with each swap
		if (!register()) document.addEventListener('DOMContentLoaded', register, { once: true });
	};
})();
