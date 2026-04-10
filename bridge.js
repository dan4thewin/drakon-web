// bridge.js — sync between server filesystem and browser IndexedDB
//
// DrakonHub's standalone.js stores diagrams in IndexedDB (db: "drakonhub_kv",
// store: "kv") with filenames as keys and JSON strings as values.
//
// This bridge:
//   1. On page load, imports .drakon files from the server into IndexedDB
//   2. Starts the app (loads local.js) only after import is done
//   3. Intercepts IndexedDB writes to sync diagram saves back to server
//
// Loaded AFTER standalone.js, INSTEAD of local.js (which we load dynamically).

(function () {
    'use strict';

    var DB_NAME = 'drakonhub_kv';
    var STORE = 'kv';
    var RECENT_KEY = 'drlauncher-recent';

    // Track which files came from the server (so we know what to sync)
    var serverFiles = {};
    // Suppress sync during initial import
    var importing = true;

    // --- IndexedDB helpers ---

    function openDb() {
        return new Promise(function (resolve, reject) {
            var request = indexedDB.open(DB_NAME, 1);
            request.onupgradeneeded = function (event) {
                event.target.result.createObjectStore(STORE);
            };
            request.onsuccess = function () { resolve(request.result); };
            request.onerror = function () { reject(request.error); };
        });
    }

    function idbPut(db, key, value) {
        return new Promise(function (resolve, reject) {
            var tx = db.transaction(STORE, 'readwrite');
            var store = tx.objectStore(STORE);
            var req = store.put(value, key);
            req.onsuccess = function () { resolve(); };
            req.onerror = function () { reject(req.error); };
        });
    }

    // --- Server API helpers ---

    function serverList() {
        return fetch('/api/list').then(function (r) { return r.json(); });
    }

    function serverOpen(path) {
        return fetch('/api/open?path=' + encodeURIComponent(path))
            .then(function (r) { return r.json(); });
    }

    function serverSave(path, content) {
        var diagram;
        try { diagram = JSON.parse(content); } catch (e) { return Promise.resolve(); }
        return fetch('/api/save', {
            method: 'POST',
            headers: { 'Content-Type': 'application/json' },
            body: JSON.stringify({ path: path, diagram: diagram })
        });
    }

    // --- Phase 1: import server files into IndexedDB ---

    function importServerFiles() {
        var db;
        return openDb().then(function (d) {
            db = d;
            return serverList();
        }).then(function (listing) {
            var files = listing.files || [];
            var dir = listing.dir || '';
            files.forEach(function (name) { serverFiles[name] = true; });
            var imports = files.map(function (name) {
                var serverPath = dir + '/' + name;
                return serverOpen(serverPath).then(function (data) {
                    return idbPut(db, name, data.content);
                });
            });
            return Promise.all(imports).then(function () {
                return { files: files, dir: dir };
            });
        }).then(function (info) {
            if (info.files.length === 0) return;
            return openDb().then(function (db2) {
                var recent = info.files.map(function (name) {
                    return { path: name, name: name };
                });
                return idbPut(db2, RECENT_KEY, JSON.stringify(recent));
            });
        });
    }

    // --- Phase 2: intercept IndexedDB writes to sync back to server ---
    //
    // BroadcastChannel only delivers to OTHER tabs, not the same page,
    // so we can't listen for standalone.js's save messages. Instead we
    // monkey-patch IDBObjectStore.prototype.put to detect writes to the
    // "kv" store in the "drakonhub_kv" database.

    function installWriteHook() {
        var origPut = IDBObjectStore.prototype.put;
        IDBObjectStore.prototype.put = function (value, key) {
            var result = origPut.call(this, value, key);
            if (importing) return result;
            // Only intercept writes to our store
            if (this.name !== STORE) return result;
            try {
                var dbName = this.transaction.db.name;
                if (dbName !== DB_NAME) return result;
            } catch (e) {
                return result;
            }
            // Only sync diagram files (keys with a dot = filename)
            if (typeof key !== 'string' || key.indexOf('.') === -1) return result;
            // Sync to server asynchronously
            var filename = key;
            var content = value;
            console.log('bridge: intercepted save for', filename);
            // Also track newly created files
            serverFiles[filename] = true;
            serverSave(filename, content).then(function () {
                console.log('bridge: synced', filename, 'to server');
            }).catch(function (err) {
                console.error('bridge: sync failed for', filename, err);
            });
            return result;
        };
    }

    // --- Phase 3: load local.js to start the app ---

    function loadLocalJs() {
        return new Promise(function (resolve, reject) {
            var script = document.createElement('script');
            script.src = '/static/js/local.js';
            script.onload = resolve;
            script.onerror = reject;
            document.body.appendChild(script);
        });
    }

    // --- Boot sequence ---

    installWriteHook();

    importServerFiles()
        .then(function () {
            console.log('bridge: server files imported into IndexedDB');
        })
        .catch(function (err) {
            console.error('bridge: import failed:', err);
        })
        .then(function () {
            importing = false;
            return loadLocalJs();
        })
        .then(function () {
            console.log('bridge: app started');
        });

})();
