'use strict';

// Runs the scenarios of the files named after the script, and prints one JSON
// line for each: {"name": "...", "error": ""} -- error is empty when it held.
//
// Usage: node run.js <script> <scenario file>...

(async () => {
  let failed = false;
  for (const file of process.argv.slice(3)) {
    for (const [name, scenario] of Object.entries(require(file))) {
      let error = '';
      try { await scenario(); } catch (e) { error = String(e && e.stack || e); failed = true; }
      process.stdout.write(JSON.stringify({ name, error }) + '\n');
    }
  }
  process.exitCode = failed ? 1 : 0;
})();
