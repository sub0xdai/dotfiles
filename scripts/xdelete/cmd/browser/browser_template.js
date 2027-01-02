(function initXDelete(globalScope) {
  "use strict";

  const TARGET_COUNT_MAX = 10000;
  const CHUNK_COUNT_MAX = 1000;
  const MODULE_COUNT_MAX = 100000;
  const SCRIPT_COUNT_MAX = 120;
  const CHUNK_GLOBAL_COUNT_MAX = 16;
  const RETRY_COUNT_MAX = 3;
  const DELAY_MS_DEFAULT = 1500;
  const DELAY_MS_MIN = 250;
  const DELAY_MS_MAX = 60000;
  const RATE_WAIT_MS_DEFAULT = 905000;
  const RATE_WAIT_MS_MIN = 1000;
  const RATE_WAIT_MS_MAX = 1800000;
  const PROGRESS_ENTRIES_MAX = 10000;
  const BODY_SNIPPET_CHARS_MAX = 300;
  const EXPECTED_USER = "__XDELETE_USER__";
  const TARGETS = "__XDELETE_TARGETS_JSON__";

  function assert(condition, message) {
    if (!condition) {
      throw new Error("xdelete assertion failed: " + message);
    }
  }

  assert(DELAY_MS_MIN <= DELAY_MS_DEFAULT, "delay min must not exceed default");
  assert(DELAY_MS_DEFAULT <= DELAY_MS_MAX, "delay default must not exceed max");
  assert(RATE_WAIT_MS_MIN <= RATE_WAIT_MS_DEFAULT, "rate wait min must not exceed default");
  assert(RATE_WAIT_MS_DEFAULT <= RATE_WAIT_MS_MAX, "rate wait default must not exceed max");
  assert(TARGET_COUNT_MAX <= PROGRESS_ENTRIES_MAX, "progress cap must cover target cap");

  function ok(value) {
    return { tag: "ok", value: value };
  }

  function err(code, message) {
    return { tag: "err", code: code, message: message };
  }

  function isDoneStatus(status) {
    return status === "success" || status === "not_found";
  }

  function isTargetKind(kind) {
    return kind === "post" || kind === "unretweet";
  }

  function targetKey(item) {
    return item.kind + " " + item.id;
  }

  function isNumericId(raw) {
    if (typeof raw !== "string") {
      return false;
    }
    if (raw.length === 0 || raw.length > 19) {
      return false;
    }
    for (let i = 0; i < raw.length; i += 1) {
      const ch = raw.charCodeAt(i);
      if (ch < 48 || ch > 57) {
        return false;
      }
    }
    return true;
  }

  function parseTargets(rawTargets) {
    assert(Array.isArray(rawTargets), "targets must be an array");
    assert(rawTargets.length <= TARGET_COUNT_MAX, "targets exceed capacity");
    const parsed = [];
    const seen = new Set();
    for (let i = 0; i < rawTargets.length; i += 1) {
      const item = rawTargets[i];
      if (!item || typeof item !== "object") {
        return err("INVALID_TARGET", "target entry at index " + i + " is not an object");
      }
      if (item.kind !== "post" && item.kind !== "unretweet") {
        return err("INVALID_TARGET", "invalid target kind at index " + i);
      }
      if (!isNumericId(item.id)) {
        return err("INVALID_TARGET", "invalid target id at index " + i);
      }
      const key = item.kind + " " + item.id;
      if (!seen.has(key)) {
        seen.add(key);
        parsed.push({ kind: item.kind, id: item.id });
      }
    }
    return ok(parsed);
  }

  function createProgressStore(storage, storageKey) {
    assert(typeof storageKey === "string", "storage key must be string");
    assert(storageKey.length > 0, "storage key must be non-empty");
    const doneByKey = new Map();
    const failedByKey = new Map();

    function verifyInvariants() {
      assert(doneByKey.size <= PROGRESS_ENTRIES_MAX, "done map exceeded cap");
      assert(failedByKey.size <= PROGRESS_ENTRIES_MAX, "failed map exceeded cap");
      for (const key of doneByKey.keys()) {
        assert(!failedByKey.has(key), "key cannot be both done and failed");
      }
    }

    function serialize() {
      return JSON.stringify({
        done: Object.fromEntries(doneByKey),
        failed: Object.fromEntries(failedByKey)
      });
    }

    function persist() {
      if (!storage) {
        return;
      }
      const payload = serialize();
      storage.setItem(storageKey, payload);
      const readBack = storage.getItem(storageKey);
      assert(readBack === payload, "localStorage write verification failed");
    }

    function load() {
      if (!storage) {
        return;
      }
      const raw = storage.getItem(storageKey);
      if (!raw) {
        return;
      }
      let parsed;
      try {
        parsed = JSON.parse(raw);
      } catch (_e) {
        return;
      }
      if (parsed && typeof parsed.done === "object" && parsed.done !== null) {
        const entries = Object.entries(parsed.done);
        const cap = Math.min(entries.length, PROGRESS_ENTRIES_MAX);
        for (let i = 0; i < cap; i += 1) {
          const [k, v] = entries[i];
          if (v === "success" || v === "not_found") {
            doneByKey.set(k, v);
          }
        }
      }
      if (parsed && typeof parsed.failed === "object" && parsed.failed !== null) {
        const entries = Object.entries(parsed.failed);
        const cap = Math.min(entries.length, PROGRESS_ENTRIES_MAX);
        for (let i = 0; i < cap; i += 1) {
          const [k, v] = entries[i];
          if (typeof v === "string" && !doneByKey.has(k)) {
            failedByKey.set(k, v);
          }
        }
      }
      verifyInvariants();
    }

    function markDone(key, status) {
      assert(isDoneStatus(status), "invalid done status");
      assert(doneByKey.size < PROGRESS_ENTRIES_MAX, "done map at capacity");
      failedByKey.delete(key);
      doneByKey.set(key, status);
      verifyInvariants();
      persist();
    }

    function markFailed(key, reason) {
      assert(typeof reason === "string", "failure reason must be string");
      assert(failedByKey.size < PROGRESS_ENTRIES_MAX, "failed map at capacity");
      if (!doneByKey.has(key)) {
        failedByKey.set(key, reason);
      }
      verifyInvariants();
      persist();
    }

    function reset() {
      doneByKey.clear();
      failedByKey.clear();
      verifyInvariants();
      if (storage) {
        storage.removeItem(storageKey);
        assert(storage.getItem(storageKey) === null, "localStorage clear failed");
      }
    }

    load();
    return {
      hasDone: function (key) { return doneByKey.has(key); },
      doneEntries: function () { return Array.from(doneByKey.entries()); },
      failedEntries: function () { return Array.from(failedByKey.entries()); },
      doneCount: function () { return doneByKey.size; },
      failedCount: function () { return failedByKey.size; },
      markDone: markDone,
      markFailed: markFailed,
      reset: reset,
      verifyInvariants: verifyInvariants
    };
  }

  function matchRelayMutationId(text, opName) {
    const pattern = new RegExp(
      "params\\s*:\\s*\\{\\s*id\\s*:\\s*[\"'`]([A-Za-z0-9_-]+)[\"'`]" +
        "\\s*,\\s*metadata\\s*:\\s*\\{[^}]*\\}\\s*,\\s*name\\s*:\\s*[\"'`]" +
        opName +
        "[\"'`]"
    );
    const m = text.match(pattern);
    return m ? m[1] : "";
  }

  function matchOperationQueryId(text, opName) {
    const p1 = new RegExp(
      "queryId\\s*:\\s*[\"'`]([A-Za-z0-9_-]+)[\"'`]\\s*,\\s*operationName\\s*:\\s*[\"'`]" +
        opName +
        "[\"'`]"
    );
    const m1 = text.match(p1);
    if (m1) {
      return m1[1];
    }
    const p2 = new RegExp(
      "operationName\\s*:\\s*[\"'`]" +
        opName +
        "[\"'`][^}]{0,160}?queryId\\s*:\\s*[\"'`]([A-Za-z0-9_-]+)[\"'`]"
    );
    const m2 = text.match(p2);
    return m2 ? m2[1] : "";
  }

  function extractFromSource(text, found) {
    if (!found.bearer_token) {
      const m = text.match(/AAAAAAAAAAAAAAAAAAAA[A-Za-z0-9%_=/+-]{40,}/);
      if (m) {
        found.bearer_token = m[0];
      }
    }
    if (!found.delete_tweet) {
      const relayId = matchRelayMutationId(text, "deleteTweetMutation");
      if (relayId) {
        found.delete_tweet = {
          query_id: relayId,
          operation_name: "deleteTweetMutation",
          variable_name: "tweetId",
          include_dark_request: false
        };
      } else {
        const legacyId = matchOperationQueryId(text, "DeleteTweet");
        if (legacyId) {
          found.delete_tweet = {
            query_id: legacyId,
            operation_name: "DeleteTweet",
            variable_name: "tweet_id",
            include_dark_request: true
          };
        }
      }
    }
    if (!found.delete_retweet) {
      const relayId = matchRelayMutationId(text, "retweetButtonUnretweetMutation");
      if (relayId) {
        found.delete_retweet = {
          query_id: relayId,
          operation_name: "retweetButtonUnretweetMutation",
          variable_name: "tweetId",
          include_dark_request: false
        };
      } else {
        const legacyId = matchOperationQueryId(text, "DeleteRetweet");
        if (legacyId) {
          found.delete_retweet = {
            query_id: legacyId,
            operation_name: "DeleteRetweet",
            variable_name: "source_tweet_id",
            include_dark_request: true
          };
        }
      }
    }
  }

  function isConfigComplete(found) {
    return Boolean(found.bearer_token && found.delete_tweet && found.delete_retweet);
  }

  function scanWebpackChunks(chunks, found) {
    if (!Array.isArray(chunks)) {
      return;
    }
    const chunkCap = Math.min(chunks.length, CHUNK_COUNT_MAX);
    let modulesScannedCount = 0;
    for (let i = 0; i < chunkCap; i += 1) {
      const chunk = chunks[i];
      if (!Array.isArray(chunk) || !chunk[1] || typeof chunk[1] !== "object") {
        continue;
      }
      const modValues = Object.values(chunk[1]);
      for (let j = 0; j < modValues.length; j += 1) {
        if (modulesScannedCount >= MODULE_COUNT_MAX) {
          return;
        }
        modulesScannedCount += 1;
        const mod = modValues[j];
        if (typeof mod !== "function") {
          continue;
        }
        extractFromSource(Function.prototype.toString.call(mod), found);
        if (isConfigComplete(found)) {
          return;
        }
      }
    }
  }

  function collectChunkArrays(env) {
    const lists = [];
    if (Array.isArray(env.chunks)) {
      lists.push(env.chunks);
    }
    if (typeof env.get_chunks_fn === "function") {
      const extra = env.get_chunks_fn();
      if (Array.isArray(extra)) {
        const cap = Math.min(extra.length, CHUNK_GLOBAL_COUNT_MAX);
        for (let i = 0; i < cap; i += 1) {
          if (Array.isArray(extra[i]) && lists.indexOf(extra[i]) === -1) {
            lists.push(extra[i]);
          }
        }
      }
    }
    return lists;
  }

  function isBundleScriptUrl(rawUrl) {
    if (typeof rawUrl !== "string" || rawUrl.length === 0) {
      return false;
    }
    try {
      const u = new URL(rawUrl);
      const host = u.hostname.toLowerCase();
      const allowed =
        host.endsWith("twimg.com") ||
        host === "x.com" ||
        host.endsWith(".x.com") ||
        host === "twitter.com" ||
        host.endsWith(".twitter.com");
      return allowed && u.pathname.endsWith(".js");
    } catch (_e) {
      return false;
    }
  }

  function scriptPriority(rawUrl) {
    const lower = rawUrl.toLowerCase();
    if (lower.includes("/main.") || lower.includes("/main-")) {
      return 0;
    }
    if (lower.includes("graphql") || lower.includes("api.") || lower.includes("api-")) {
      return 1;
    }
    if (lower.includes("shared") || lower.includes("bundle")) {
      return 2;
    }
    return 3;
  }

  function collectScriptUrls(env) {
    const seen = new Set();
    const urls = [];
    if (env.doc && env.doc.scripts) {
      const scripts = Array.from(env.doc.scripts);
      for (let i = 0; i < scripts.length && urls.length < SCRIPT_COUNT_MAX; i += 1) {
        const src = scripts[i] && scripts[i].src ? String(scripts[i].src) : "";
        if (isBundleScriptUrl(src) && !seen.has(src)) {
          seen.add(src);
          urls.push(src);
        }
      }
    }
    if (env.perf && typeof env.perf.getEntriesByType === "function") {
      const entries = env.perf.getEntriesByType("resource") || [];
      for (let i = 0; i < entries.length && urls.length < SCRIPT_COUNT_MAX; i += 1) {
        const name = entries[i] && entries[i].name ? String(entries[i].name) : "";
        if (isBundleScriptUrl(name) && !seen.has(name)) {
          seen.add(name);
          urls.push(name);
        }
      }
    }
    urls.sort(function (a, b) { return scriptPriority(a) - scriptPriority(b); });
    return urls;
  }

  async function scanScriptBundles(env, found, diag) {
    const urls = collectScriptUrls(env);
    diag.scripts_found_count = urls.length;
    for (let i = 0; i < urls.length; i += 1) {
      if (isConfigComplete(found)) {
        return;
      }
      try {
        const resp = await env.fetch_fn(urls[i], { credentials: "omit" });
        if (resp && resp.ok) {
          diag.scripts_fetched_count += 1;
          const text = await resp.text();
          extractFromSource(text, found);
        } else {
          diag.scripts_failed_count += 1;
        }
      } catch (_e) {
        diag.scripts_failed_count += 1;
      }
    }
  }

  async function discoverApiConfig(env, overrides) {
    assert(env !== null, "env is required");
    assert(typeof env.fetch_fn === "function", "fetch_fn is required");
    const found = {
      bearer_token: overrides && overrides.bearer_token ? String(overrides.bearer_token) : "",
      delete_tweet:
        overrides && overrides.delete_tweet_query_id
          ? {
              query_id: String(overrides.delete_tweet_query_id),
              operation_name: String(
                overrides.delete_tweet_operation || "deleteTweetMutation"
              ),
              variable_name: String(overrides.delete_tweet_variable || "tweetId"),
              include_dark_request: false
            }
          : null,
      delete_retweet:
        overrides && overrides.delete_retweet_query_id
          ? {
              query_id: String(overrides.delete_retweet_query_id),
              operation_name: String(
                overrides.delete_retweet_operation || "retweetButtonUnretweetMutation"
              ),
              variable_name: String(overrides.delete_retweet_variable || "tweetId"),
              include_dark_request: false
            }
          : null
    };
    const diag = {
      chunk_globals_count: 0,
      scripts_found_count: 0,
      scripts_fetched_count: 0,
      scripts_failed_count: 0
    };
    const chunkLists = collectChunkArrays(env);
    diag.chunk_globals_count = chunkLists.length;
    for (let i = 0; i < chunkLists.length && !isConfigComplete(found); i += 1) {
      scanWebpackChunks(chunkLists[i], found);
    }
    if (!isConfigComplete(found)) {
      await scanScriptBundles(env, found, diag);
    }
    const diagText =
      " (chunks=" +
      diag.chunk_globals_count +
      ", scripts=" +
      diag.scripts_found_count +
      ", fetched=" +
      diag.scripts_fetched_count +
      ", failed=" +
      diag.scripts_failed_count +
      ", found_bearer=" +
      Boolean(found.bearer_token) +
      ", found_del=" +
      Boolean(found.delete_tweet) +
      ", found_unrt=" +
      Boolean(found.delete_retweet) +
      ")";
    if (!found.bearer_token) {
      return err("DISCOVERY_FAILED", "could not discover X web bearer token" + diagText);
    }
    if (!found.delete_tweet) {
      return err("DISCOVERY_FAILED", "could not discover DeleteTweet queryId" + diagText);
    }
    if (!found.delete_retweet) {
      return err("DISCOVERY_FAILED", "could not discover DeleteRetweet queryId" + diagText);
    }
    return ok(found);
  }

  function readCookie(cookieHeader, name) {
    if (typeof cookieHeader !== "string" || cookieHeader.length === 0) {
      return "";
    }
    const parts = cookieHeader.split(";");
    const cap = Math.min(parts.length, 200);
    for (let i = 0; i < cap; i += 1) {
      const part = parts[i].trim();
      if (part.startsWith(name + "=")) {
        return decodeURIComponent(part.slice(name.length + 1));
      }
    }
    return "";
  }

  function isAllowedHost(hostname) {
    const h = String(hostname || "").toLowerCase();
    return h === "x.com" || h === "twitter.com" || h === "www.x.com" || h === "mobile.x.com";
  }

  function buildHeaders(apiConfig, csrfToken) {
    return {
      authorization: "Bearer " + apiConfig.bearer_token,
      "content-type": "application/json",
      "x-csrf-token": csrfToken,
      "x-twitter-auth-type": "OAuth2Session",
      "x-twitter-active-user": "yes"
    };
  }

  function findProfileHandleFromDom(doc, wantLower) {
    if (!doc || typeof doc.querySelector !== "function") {
      return { screen_name: "", verified_by: "" };
    }
    const profileLink = doc.querySelector('a[data-testid="AppTabBar_Profile_Link"]');
    if (profileLink && typeof profileLink.getAttribute === "function") {
      const href = String(profileLink.getAttribute("href") || "");
      if (href.startsWith("/") && href.length > 1) {
        return { screen_name: href.slice(1).split("/")[0], verified_by: "profile_link" };
      }
    }
    const switcher = doc.querySelector('[data-testid="SideNav_AccountSwitcher_Button"]');
    if (switcher && typeof switcher.textContent === "string") {
      const m = switcher.textContent.match(/@([A-Za-z0-9_]{1,32})/);
      if (m) {
        return { screen_name: m[1], verified_by: "account_switcher" };
      }
    }
    if (typeof doc.querySelectorAll === "function") {
      const links = doc.querySelectorAll("header a[href], nav a[href]");
      const cap = Math.min(links.length, 100);
      for (let i = 0; i < cap; i += 1) {
        const a = links[i];
        const label = String(
          (a.getAttribute && a.getAttribute("aria-label")) || a.textContent || ""
        ).trim().toLowerCase();
        const href = String((a.getAttribute && a.getAttribute("href")) || "");
        if (label === "profile" && href.startsWith("/") && href.length > 1) {
          return { screen_name: href.slice(1).split("/")[0], verified_by: "nav_profile" };
        }
      }
    }
    const header = doc.querySelector("header, nav");
    if (header && typeof header.textContent === "string") {
      const handles = header.textContent.match(/@([A-Za-z0-9_]{1,32})/g) || [];
      for (let i = 0; i < handles.length && i < 20; i += 1) {
        const candidate = handles[i].slice(1);
        if (candidate.toLowerCase() === wantLower) {
          return { screen_name: candidate, verified_by: "header_handle" };
        }
      }
      if (handles.length > 0) {
        return { screen_name: handles[0].slice(1), verified_by: "header_handle" };
      }
    }
    return { screen_name: "", verified_by: "" };
  }

  async function verifySession(env, _apiConfig, expectedUser) {
    assert(typeof expectedUser === "string", "expectedUser must be string");
    assert(expectedUser.length > 0, "expectedUser must be non-empty");
    const host = env.loc && env.loc.hostname ? String(env.loc.hostname) : "";
    if (!isAllowedHost(host)) {
      return err("WRONG_ORIGIN", "open https://x.com first; current host is " + host);
    }
    const csrfToken = readCookie(env.doc ? env.doc.cookie : "", "ct0");
    if (!csrfToken) {
      return err("NOT_LOGGED_IN", "missing ct0 cookie; log into x.com first");
    }
    const want = expectedUser.replace(/^@/, "").toLowerCase();
    const domHit = findProfileHandleFromDom(env.doc, want);
    if (!domHit.screen_name) {
      return err(
        "ACCOUNT_UNVERIFIED",
        "could not verify logged-in username from sidebar; open https://x.com/" + want
      );
    }
    if (domHit.screen_name.toLowerCase() !== want) {
      return err(
        "ACCOUNT_MISMATCH",
        "logged in as @" + domHit.screen_name + ", expected @" + want + "; aborting"
      );
    }
    return ok({
      host: host,
      csrf_token: csrfToken,
      screen_name: domHit.screen_name,
      verified_by: domHit.verified_by
    });
  }

  function snippet(raw) {
    const clean = String(raw || "").replace(/\s+/g, " ").trim();
    if (clean.length > BODY_SNIPPET_CHARS_MAX) {
      return clean.slice(0, BODY_SNIPPET_CHARS_MAX) + "...";
    }
    return clean;
  }

  function parseRateWaitMs(headers, nowMs) {
    if (!headers || typeof headers.get !== "function") {
      return RATE_WAIT_MS_DEFAULT;
    }
    const resetRaw = headers.get("x-rate-limit-reset");
    if (resetRaw) {
      const resetSec = Number.parseInt(String(resetRaw).trim(), 10);
      if (Number.isFinite(resetSec) && resetSec > 0) {
        const deltaMs = resetSec * 1000 + 5000 - nowMs;
        if (deltaMs < RATE_WAIT_MS_MIN) {
          return RATE_WAIT_MS_MIN;
        }
        if (deltaMs > RATE_WAIT_MS_MAX) {
          return RATE_WAIT_MS_MAX;
        }
        return deltaMs;
      }
    }
    return RATE_WAIT_MS_DEFAULT;
  }

  function parseDeleteResponse(targetKind, httpStatus, bodyText) {
    assert(isTargetKind(targetKind), "invalid target kind");
    assert(typeof httpStatus === "number", "httpStatus must be number");
    if (httpStatus === 401 || httpStatus === 403) {
      return err("AUTH_OR_FORBIDDEN", "HTTP " + httpStatus + ": " + snippet(bodyText));
    }
    if (httpStatus === 404) {
      return err("ENDPOINT_NOT_FOUND", "HTTP 404: " + snippet(bodyText));
    }
    if (httpStatus === 429) {
      return err("RATE_LIMITED", "HTTP 429: " + snippet(bodyText));
    }
    if (httpStatus < 200 || httpStatus >= 300) {
      return err("HTTP_ERROR", "HTTP " + httpStatus + ": " + snippet(bodyText));
    }
    let parsed;
    try {
      parsed = JSON.parse(bodyText);
    } catch (_e) {
      return err("INVALID_JSON", "non-JSON response: " + snippet(bodyText));
    }
    if (Array.isArray(parsed.errors) && parsed.errors.length > 0) {
      const first = parsed.errors[0];
      const code = first && typeof first.code === "number" ? first.code : 0;
      if (code === 144 || code === 34) {
        return ok("not_found");
      }
      const msg = first && first.message ? String(first.message) : snippet(bodyText);
      return err("GRAPHQL_ERROR", "GraphQL error (code " + code + "): " + msg);
    }
    if (targetKind === "post") {
      if (parsed.data && parsed.data.delete_tweet) {
        return ok("success");
      }
      return err("UNCONFIRMED", "delete_tweet missing in response: " + snippet(bodyText));
    }
    if (parsed.data && parsed.data.unretweet) {
      return ok("success");
    }
    return err("UNCONFIRMED", "unretweet missing in response: " + snippet(bodyText));
  }

  function buildMutationRequest(session, apiConfig, item) {
    const op = item.kind === "post" ? apiConfig.delete_tweet : apiConfig.delete_retweet;
    const vars = {};
    vars[op.variable_name] = item.id;
    if (op.include_dark_request) {
      vars.dark_request = false;
    }
    return {
      url: "https://" + session.host + "/i/api/graphql/" + op.query_id + "/" + op.operation_name,
      body: JSON.stringify({
        variables: vars,
        queryId: op.query_id
      })
    };
  }

  async function executeWithRetries(env, session, apiConfig, item, isStoppedFn) {
    assert(typeof isStoppedFn === "function", "isStoppedFn is required");
    const req = buildMutationRequest(session, apiConfig, item);
    const headers = buildHeaders(apiConfig, session.csrf_token);
    for (let attempt = 1; attempt <= RETRY_COUNT_MAX; attempt += 1) {
      if (isStoppedFn()) {
        return err("STOPPED", "stopped by user");
      }
      let resp;
      let bodyText = "";
      try {
        resp = await env.fetch_fn(req.url, {
          method: "POST",
          credentials: "include",
          headers: headers,
          body: req.body
        });
        bodyText = await resp.text();
      } catch (networkErr) {
        if (attempt === RETRY_COUNT_MAX) {
          return err("NETWORK_ERROR", String(networkErr));
        }
        await env.sleep_ms_fn(1000 * attempt);
        continue;
      }
      const outcome = parseDeleteResponse(item.kind, resp.status, bodyText);
      if (outcome.tag === "ok") {
        return outcome;
      }
      if (outcome.code === "RATE_LIMITED" && attempt < RETRY_COUNT_MAX) {
        const waitMs = parseRateWaitMs(resp.headers, env.now_ms_fn());
        env.logger.warn("Rate limited (429). Waiting " + Math.round(waitMs / 1000) + "s...");
        await env.sleep_ms_fn(waitMs);
        continue;
      }
      if (resp.status >= 500 && attempt < RETRY_COUNT_MAX) {
        await env.sleep_ms_fn(1000 * attempt);
        continue;
      }
      return outcome;
    }
    return err("RETRY_EXHAUSTED", "exceeded max retries");
  }

  function isFatalErrorCode(code) {
    return (
      code === "AUTH_OR_FORBIDDEN" ||
      code === "ENDPOINT_NOT_FOUND" ||
      code === "STOPPED"
    );
  }

  function clampDelayMs(rawDelayMs) {
    if (typeof rawDelayMs !== "number" || !Number.isFinite(rawDelayMs)) {
      return DELAY_MS_DEFAULT;
    }
    if (rawDelayMs < DELAY_MS_MIN) {
      return DELAY_MS_MIN;
    }
    if (rawDelayMs > DELAY_MS_MAX) {
      return DELAY_MS_MAX;
    }
    return Math.round(rawDelayMs);
  }

  function createRunner(rawTargets, expectedUser, env) {
    const parsedTargets = parseTargets(rawTargets);
    assert(parsedTargets.tag === "ok", "embedded targets must be valid");
    const targets = parsedTargets.value;
    const storageKey = "xdelete_progress_" + expectedUser.replace(/^@/, "").toLowerCase();
    const store = createProgressStore(env.storage, storageKey);
    let stopRequested = false;
    let running = false;

    function status() {
      let postsRemaining = 0;
      let repostsRemaining = 0;
      for (let i = 0; i < targets.length; i += 1) {
        if (store.hasDone(targetKey(targets[i]))) {
          continue;
        }
        if (targets[i].kind === "post") {
          postsRemaining += 1;
        } else {
          repostsRemaining += 1;
        }
      }
      const summary = {
        user: expectedUser,
        total_count: targets.length,
        done_count: store.doneCount(),
        failed_count: store.failedCount(),
        remaining_count: postsRemaining + repostsRemaining,
        posts_remaining_count: postsRemaining,
        reposts_remaining_count: repostsRemaining,
        running: running
      };
      env.logger.log("xdelete status:", summary);
      return summary;
    }

    async function preflight(options) {
      const apiRes = await discoverApiConfig(env, options);
      if (apiRes.tag !== "ok") {
        env.logger.error("xdelete error [" + apiRes.code + "]: " + apiRes.message);
        return apiRes;
      }
      const sessionRes = await verifySession(env, apiRes.value, expectedUser);
      if (sessionRes.tag !== "ok") {
        env.logger.error("xdelete error [" + sessionRes.code + "]: " + sessionRes.message);
        return sessionRes;
      }
      return ok({ api: apiRes.value, session: sessionRes.value });
    }

    async function dryRun(options) {
      const pre = await preflight(options);
      if (pre.tag !== "ok") {
        return pre;
      }
      const summary = status();
      env.logger.log(
        "DRY RUN OK for @" +
          pre.value.session.screen_name +
          " (" +
          pre.value.session.verified_by +
          "). " +
          pre.value.api.delete_tweet.operation_name +
          "=" +
          pre.value.api.delete_tweet.query_id +
          ", " +
          pre.value.api.delete_retweet.operation_name +
          "=" +
          pre.value.api.delete_retweet.query_id +
          ". Would remove " +
          summary.remaining_count +
          " items (" +
          summary.posts_remaining_count +
          " posts, " +
          summary.reposts_remaining_count +
          " reposts). Nothing was deleted."
      );
      return ok({ session: pre.value.session, api: pre.value.api, summary: summary });
    }

    async function processOne(preValue, item, index, counters) {
      const key = targetKey(item);
      const prefix = "[" + (index + 1) + "/" + targets.length + "]";
      const res = await executeWithRetries(
        env,
        preValue.session,
        preValue.api,
        item,
        function () { return stopRequested; }
      );
      if (res.tag === "ok") {
        store.markDone(key, res.value);
        counters.processed_count += 1;
        if (res.value === "not_found") {
          counters.gone_count += 1;
          env.logger.log(prefix + " already gone " + item.id);
        } else if (item.kind === "post") {
          counters.deleted_count += 1;
          env.logger.log(prefix + " deleted " + item.id);
        } else {
          counters.unreposted_count += 1;
          env.logger.log(prefix + " unreposted " + item.id);
        }
        return null;
      }
      if (isFatalErrorCode(res.code)) {
        env.logger.error(prefix + " fatal [" + res.code + "]: " + res.message);
        return res;
      }
      counters.failed_count += 1;
      counters.processed_count += 1;
      store.markFailed(key, res.code + ": " + res.message);
      env.logger.warn(prefix + " failed " + key + ": " + res.message);
      return null;
    }

    async function run(options) {
      if (running) {
        return err("ALREADY_RUNNING", "xdelete.run() is already running");
      }
      const pre = await preflight(options);
      if (pre.tag !== "ok") {
        return pre;
      }
      const opts = options || {};
      const delayMs = clampDelayMs(opts.delay_ms);
      const limitCount =
        typeof opts.limit_count === "number" && opts.limit_count > 0
          ? Math.min(Math.floor(opts.limit_count), targets.length)
          : targets.length;
      running = true;
      stopRequested = false;
      const counters = {
        processed_count: 0,
        deleted_count: 0,
        unreposted_count: 0,
        gone_count: 0,
        failed_count: 0
      };
      let fatalErr = null;
      try {
        for (let i = 0; i < targets.length; i += 1) {
          if (stopRequested || counters.processed_count >= limitCount) {
            break;
          }
          if (store.hasDone(targetKey(targets[i]))) {
            continue;
          }
          fatalErr = await processOne(pre.value, targets[i], i, counters);
          if (fatalErr) {
            break;
          }
          if (!stopRequested && counters.processed_count < limitCount && i + 1 < targets.length) {
            await env.sleep_ms_fn(delayMs);
          }
        }
      } finally {
        running = false;
      }
      const summary = {
        deleted_count: counters.deleted_count,
        unreposted_count: counters.unreposted_count,
        already_gone_count: counters.gone_count,
        failed_count: counters.failed_count,
        total_done_count: store.doneCount(),
        remaining_count: targets.length - store.doneCount(),
        stopped: stopRequested
      };
      env.logger.log("xdelete run finished:", summary);
      return fatalErr ? err(fatalErr.code, fatalErr.message) : ok(summary);
    }

    function stop() {
      stopRequested = true;
      env.logger.log("xdelete stop requested; halting after current item.");
    }

    function exportLog() {
      const lines = ["# user " + expectedUser];
      const entries = store.doneEntries();
      for (let i = 0; i < entries.length; i += 1) {
        lines.push(entries[i][0] + " " + entries[i][1]);
      }
      const content = lines.join("\n") + "\n";
      if (
        env.doc &&
        typeof env.doc.createElement === "function" &&
        typeof Blob !== "undefined" &&
        typeof URL !== "undefined" &&
        typeof URL.createObjectURL === "function"
      ) {
        const blob = new Blob([content], { type: "text/plain;charset=utf-8" });
        const link = env.doc.createElement("a");
        link.href = URL.createObjectURL(blob);
        link.download = "done.log";
        link.click();
        URL.revokeObjectURL(link.href);
      }
      return content;
    }

    function resetProgress() {
      if (running) {
        return err("ALREADY_RUNNING", "stop the run before resetting progress");
      }
      store.reset();
      env.logger.log("xdelete progress cleared.");
      return ok(true);
    }

    return {
      dryRun: dryRun,
      run: run,
      stop: stop,
      status: status,
      exportLog: exportLog,
      resetProgress: resetProgress
    };
  }

  function findWebpackChunkGlobals(scope) {
    const out = [];
    let keys;
    try {
      keys = Object.keys(scope);
    } catch (_e) {
      return out;
    }
    for (let i = 0; i < keys.length && out.length < CHUNK_GLOBAL_COUNT_MAX; i += 1) {
      if (keys[i].toLowerCase().includes("webpackchunk")) {
        const val = scope[keys[i]];
        if (Array.isArray(val)) {
          out.push(val);
        }
      }
    }
    return out;
  }

  function defaultEnv() {
    return {
      fetch_fn: typeof globalScope.fetch === "function"
        ? globalScope.fetch.bind(globalScope)
        : function () { throw new Error("fetch unavailable"); },
      sleep_ms_fn: function (ms) {
        return new Promise(function (resolve) { setTimeout(resolve, ms); });
      },
      now_ms_fn: function () { return Date.now(); },
      storage: globalScope.localStorage || null,
      doc: globalScope.document || null,
      loc: globalScope.location || null,
      perf: globalScope.performance || null,
      chunks: globalScope.webpackChunk_twitter_responsive_web || null,
      get_chunks_fn: function () { return findWebpackChunkGlobals(globalScope); },
      logger: globalScope.console || console
    };
  }

  globalScope.__xdeleteCreateRunner = createRunner;
  if (Array.isArray(TARGETS)) {
    const runner = createRunner(TARGETS, EXPECTED_USER, defaultEnv());
    globalScope.xdelete = runner;
    const logger = globalScope.console || console;
    logger.log(
      "xdelete loaded (" +
        TARGETS.length +
        " targets for @" +
        EXPECTED_USER +
        "). Commands: await xdelete.dryRun(), await xdelete.run({ limit_count: 1 }), " +
        "await xdelete.run(), xdelete.stop(), xdelete.status(), xdelete.exportLog()"
    );
  }
})(typeof window !== "undefined" ? window : globalThis);
