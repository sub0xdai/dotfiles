# xdelete

Deletes posts and removes reposts listed in `ids.txt` (`post <id>` or `unretweet <source_id>`).
Deletion is permanent.

## Browser-side ($0, no API credits)

Generate a self-contained DevTools console script from `ids.txt`:

~~~sh
go run ./cmd/browser -ids ids.txt -user sub0x_ -out xdelete-browser.js
xclip -selection clipboard < xdelete-browser.js
~~~

Open `https://x.com/sub0x_` while logged in, open DevTools Console, paste the script, and run:

~~~js
await xdelete.dryRun()                   // discovers live x-web Relay mutation IDs and verifies account
await xdelete.run({ limit_count: 1 })    // live smoke test on 1 target
await xdelete.run()                      // processes remaining targets (resumes via localStorage)
~~~

Controls: `xdelete.stop()`, `xdelete.status()`, `xdelete.exportLog()`, `xdelete.resetProgress()`.

## Recommended: OAuth 2.0 for new apps

As of 2 Jan 2027, X documentation says OAuth 1.0a is disabled for newly created apps and will be retired on 31 Mar 2027. Use OAuth 2.0 unless you already have an older app with OAuth 1.0a enabled.

1. Download your X data archive first (X Settings > Your account > Download an archive of your data). Keep it as a backup.
2. Create an app at https://developer.x.com. Enable OAuth 2.0 and choose **Native App** as the app type. Allow read and write access.
3. Register this callback URL exactly: `http://127.0.0.1:8765/callback`.
4. Copy the OAuth 2.0 Client ID from the app's Keys and Tokens section.
5. The pay-per-use API needs credits. Add credits in the Developer Console and check current pricing there.
6. Install Go 1.22 or later.

From this folder, run:

~~~sh
export X_CLIENT_ID='your-oauth2-client-id'

go run . -oauth2                  # dry run: deletes nothing
go run . -oauth2 -dry-run=false   # actually deletes
~~~

Each run prints a URL. Open it in a browser on the same computer and authorize the app as @sub0x_. You have five minutes. The script receives the response on your own computer.

The dry run requests only `tweet.read`, `users.read` and `offline.access`. The actual deletion also requests `tweet.write`. The script refreshes expired tokens automatically and keeps all tokens in memory only.

If you use a confidential app instead of a Native App, also set `X_CLIENT_SECRET` to its OAuth 2.0 Client Secret. Run this only on your own machine and do not share credentials.

Both runs check GET /2/users/me and stop if the account is not @sub0x_.

## Resume and files

- Rerun the same command to resume. Completed actions and 404s (already gone) are recorded in `done.log` and skipped.
- If you already started deleting with the previous version, copy its `done.log` into this folder before running.
- Failed actions go to `done.log.failed` and are retried on the next run.
- Options: `-ids ids.txt`, `-log done.log`, `-user sub0x_`.
- Rate limits are per endpoint. The script waits automatically when X reports that the limit is reached.

## Legacy credentials

If you have an existing app with OAuth 1.0a enabled, set its permissions to Read and Write before generating the access token and secret. Then run without `-oauth2`:

~~~sh
export X_API_KEY='your-api-key'
export X_API_SECRET='your-api-secret'
export X_ACCESS_TOKEN='your-access-token'
export X_ACCESS_SECRET='your-access-token-secret'

go run .                  # dry run: checks the account and lists targets, deletes nothing
go run . -dry-run=false   # actually deletes
~~~
Alternatively, you can still supply an existing OAuth 2.0 user access token in `X_OAUTH2_TOKEN` and run without `-oauth2`. That manual token is not refreshed automatically.

When finished, unset the variables or close the terminal, and revoke app access you no longer need at https://x.com/settings/connected_apps.
