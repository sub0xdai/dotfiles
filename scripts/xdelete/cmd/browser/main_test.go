package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestGenerateAndVerifyNodeRuntime(t *testing.T) {
	tmpDir := t.TempDir()
	idsPath := filepath.Join(tmpDir, "ids.txt")
	outPath := filepath.Join(tmpDir, "xdelete-browser.js")
	idsContent := strings.Join([]string{
		"# sample targets",
		"post 2138559402093551810",
		"post 2138559402093551810",
		"post 2138540050384331010",
		"unretweet 2107760341493174440",
	}, "\n")
	if err := os.WriteFile(idsPath, []byte(idsContent), 0644); err != nil {
		t.Fatalf("write ids: %v", err)
	}
	count, err := generate(idsPath, "browser_template.js", outPath, "@sub0x_")
	if err != nil {
		t.Fatalf("generate failed: %v", err)
	}
	if count != 3 {
		t.Fatalf("expected 3 unique targets, got %d", count)
	}
	generated, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("read output: %v", err)
	}
	for i, line := range strings.Split(string(generated), "\n") {
		if len(line) > 100 {
			t.Fatalf("line %d exceeds 100 chars (%d): %s", i+1, len(line), line)
		}
	}
	nodePath, err := exec.LookPath("node")
	if err != nil {
		t.Skip("node not installed")
	}
	syntaxCmd := exec.Command(nodePath, "--check", outPath)
	if out, err := syntaxCmd.CombinedOutput(); err != nil {
		t.Fatalf("node --check failed: %v\n%s", err, out)
	}
	harness := buildNodeHarness(outPath)
	testCmd := exec.Command(nodePath, "-e", harness)
	if out, err := testCmd.CombinedOutput(); err != nil {
		t.Fatalf("node behavior test failed: %v\n%s", err, out)
	}
}

func buildNodeHarness(scriptPath string) string {
	return `
const fs = require("fs");
const vm = require("vm");
const assert = require("assert");
const code = fs.readFileSync(` + quoteJS(scriptPath) + `, "utf8");
const storeMap = new Map();
const storage = {
  getItem: (k) => (storeMap.has(k) ? storeMap.get(k) : null),
  setItem: (k, v) => { storeMap.set(k, String(v)); },
  removeItem: (k) => { storeMap.delete(k); }
};
const calls = [];
const fakeBearer = "AAAAAAAAAAAAAAAAAAAAANRILgAAAAAAnNwIzUejRCOuH5E6I8xnZz4puTs%3Dtest";
const chunkFn = function () {
  return {
    b: "AAAAAAAAAAAAAAAAAAAAANRILgAAAAAAnNwIzUejRCOuH5E6I8xnZz4puTs%3Dtest",
    a: { queryId:"QID_DEL",operationName:"DeleteTweet" },
    c: { queryId:"QID_UNRT",operationName:"DeleteRetweet" }
  };
};
function makeResp(status, bodyObj, headersMap) {
  const text = JSON.stringify(bodyObj);
  return {
    ok: status >= 200 && status < 300,
    status: status,
    headers: { get: (k) => (headersMap && headersMap[k.toLowerCase()]) || null },
    text: async () => text,
    json: async () => bodyObj
  };
}
const ctx = {
  console: { log: () => {}, warn: () => {}, error: () => {} },
  setTimeout: setTimeout,
  Date: Date,
  URL: URL
};
vm.createContext(ctx);
vm.runInContext(code, ctx);
const createRunner = ctx.__xdeleteCreateRunner;
assert.strictEqual(typeof createRunner, "function");

async function runTests() {
  let mode = "ok";
  const makeDoc = (handle) => ({
    cookie: "ct0=test_csrf_token; other=1",
    scripts: [],
    querySelector: (sel) => {
      if (sel === '[data-testid="SideNav_AccountSwitcher_Button"]') {
        return { textContent: "Display Name @" + handle };
      }
      return null;
    },
    querySelectorAll: () => []
  });
  const env = {
    fetch_fn: async (url, init) => {
      calls.push({ url, init });
      if (mode === "forbidden") {
        return makeResp(403, { errors: [{ message: "forbidden" }] });
      }
      if (url.includes("/QID_DEL/DeleteTweet")) {
        const body = JSON.parse(init.body);
        if (body.variables.tweet_id === "2138540050384331010") {
          return makeResp(200, { errors: [{ code: 144, message: "No status found" }] });
        }
        return makeResp(200, { data: { delete_tweet: { tweet_results: {} } } });
      }
      if (url.includes("/QID_UNRT/DeleteRetweet")) {
        return makeResp(200, { data: { unretweet: { source_tweet_results: {} } } });
      }
      return makeResp(404, {});
    },
    sleep_ms_fn: async () => {},
    now_ms_fn: () => 1700000000000,
    storage: storage,
    doc: makeDoc("other_user"),
    loc: { hostname: "x.com" },
    chunks: [[ [1], { 1: chunkFn } ]],
    logger: { log: () => {}, warn: () => {}, error: () => {} }
  };
  const targets = [
    { kind: "post", id: "2138559402093551810" },
    { kind: "post", id: "2138540050384331010" },
    { kind: "unretweet", id: "2107760341493174440" }
  ];
  const r = createRunner(targets, "sub0x_", env);
  mode = "wrong_user";
  const bad = await r.dryRun();
  assert.strictEqual(bad.tag, "err");
  assert.strictEqual(bad.code, "ACCOUNT_MISMATCH");

  env.doc = makeDoc("sub0x_");
  mode = "ok";
  const dry = await r.dryRun();
  assert.strictEqual(dry.tag, "ok");
  assert.strictEqual(dry.value.api.bearer_token, fakeBearer);
  assert.strictEqual(dry.value.api.delete_tweet.query_id, "QID_DEL");
  assert.strictEqual(dry.value.api.delete_retweet.query_id, "QID_UNRT");
  assert.strictEqual(dry.value.summary.remaining_count, 3);

  const one = await r.run({ limit_count: 1, delay_ms: 250 });
  assert.strictEqual(one.tag, "ok");
  assert.strictEqual(one.value.deleted_count, 1);
  assert.strictEqual(one.value.remaining_count, 2);

  const rest = await r.run({ delay_ms: 250 });
  assert.strictEqual(rest.tag, "ok");
  assert.strictEqual(rest.value.already_gone_count, 1);
  assert.strictEqual(rest.value.unreposted_count, 1);
  assert.strictEqual(rest.value.remaining_count, 0);

  const logOut = r.exportLog();
  assert(logOut.includes("post 2138559402093551810 success"));
  assert(logOut.includes("post 2138540050384331010 not_found"));
  assert(logOut.includes("unretweet 2107760341493174440 success"));

  r.resetProgress();
  mode = "forbidden";
  const forb = await r.run({ delay_ms: 250 });
  assert.strictEqual(forb.tag, "err");
  assert.strictEqual(forb.code, "AUTH_OR_FORBIDDEN");
  assert.strictEqual(r.status().done_count, 0);

  const bundleUrl = "https://abs.twimg.com/x-web/x-web/assets/df2d7bdf4.js";
  const relayPayloads = [];
  const envPerf = {
    fetch_fn: async (url, init) => {
      if (url === bundleUrl) {
        const q = String.fromCharCode(96);
        const js =
          "const t=" + q + "AAAAAAAAAAAAAAAAAAAAANRILgAAAAAAnNwIzUejRCOuH5E6I8xnZz4puTs=test" + q +
          ";params:{id:" + q + "6DqoQrCrai4VWFRVzm9pDg" + q +
          ",metadata:{},name:" + q + "deleteTweetMutation" + q + "}" +
          "params:{id:" + q + "TSIYEnua4u_yleM5nrWzFw" + q +
          ",metadata:{},name:" + q + "retweetButtonUnretweetMutation" + q + "}";
        return { ok: true, status: 200, text: async () => js };
      }
      if (url.includes("settings.json")) {
        return makeResp(200, { screen_name: "sub0x_" });
      }
      if (url.includes("/6DqoQrCrai4VWFRVzm9pDg/deleteTweetMutation")) {
        relayPayloads.push(JSON.parse(init.body));
        return makeResp(200, { data: { delete_tweet: { tweet_results: {} } } });
      }
      if (url.includes("/TSIYEnua4u_yleM5nrWzFw/retweetButtonUnretweetMutation")) {
        relayPayloads.push(JSON.parse(init.body));
        return makeResp(200, { data: { unretweet: { source_tweet_results: {} } } });
      }
      return makeResp(404, {});
    },
    sleep_ms_fn: async () => {},
    now_ms_fn: () => 1700000000000,
    storage: storage,
    doc: {
      cookie: "ct0=test_csrf_token",
      scripts: [],
      querySelector: () => null,
      querySelectorAll: () => [{
        getAttribute: (k) => (k === "href" ? "/sub0x_" : "Profile"),
        textContent: "Profile"
      }]
    },
    loc: { hostname: "x.com" },
    perf: { getEntriesByType: () => [{ name: bundleUrl }] },
    chunks: null,
    logger: { log: () => {}, warn: () => {}, error: () => {} }
  };
  const rPerf = createRunner(targets, "sub0x_", envPerf);
  const dryPerf = await rPerf.dryRun();
  assert.strictEqual(dryPerf.tag, "ok");
  assert.strictEqual(dryPerf.value.api.delete_tweet.query_id, "6DqoQrCrai4VWFRVzm9pDg");
  assert.strictEqual(dryPerf.value.api.delete_tweet.operation_name, "deleteTweetMutation");
  assert.strictEqual(dryPerf.value.api.delete_retweet.query_id, "TSIYEnua4u_yleM5nrWzFw");
  const relayRun = await rPerf.run({ delay_ms: 250 });
  assert.strictEqual(relayRun.tag, "ok");
  assert.strictEqual(relayRun.value.deleted_count, 2);
  assert.strictEqual(relayRun.value.unreposted_count, 1);
  assert.strictEqual(relayPayloads[0].variables.tweetId, "2138559402093551810");
  assert.strictEqual(relayPayloads[2].variables.tweetId, "2107760341493174440");
}
runTests().catch((e) => { console.error(e); process.exit(1); });
`
}

func quoteJS(s string) string {
	escaped := strings.ReplaceAll(s, "\\", "\\\\")
	escaped = strings.ReplaceAll(escaped, "\"", "\\\"")
	return "\"" + escaped + "\""
}
