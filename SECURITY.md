# Security policy

Xamend B0 is a read-only prototype that works on embedded synthetic data. It does not touch real XAMPP installations, services, databases, credentials or the network.

## Reporting a vulnerability

Use GitHub's **private vulnerability reporting** for this repository (Security tab → "Report a vulnerability"). If you do not see that button, open an issue that says only that you need a private channel; do not include details. Maintainer response times are not guaranteed.

## Never share

Raw logs, `httpd.conf`/`my.ini` contents, passwords or tokens, database files or dumps, usernames and full local paths. Describe the problem and redact.

## If you exposed a password, token or key

Assume it is compromised, even if you removed it quickly. Editing or deleting an issue, comment or commit does not undo it: copies may remain in history, notifications, forks and caches.

1. **Revoke or change it first**, where it was issued (for example the database account, phpMyAdmin login or hosting provider). Change it everywhere else you used it.
2. Check that service for access you do not recognize.
3. Then remove it from the issue or comment, or ask a maintainer to. If it was committed, tell a maintainer privately; do not rewrite shared history yourself.

Never send the secret itself in a report. Say what kind it was and where it appeared.

## Scope

In scope: parser bounds or crashes, output leaking private data, anything that makes `doctor` read the host or write files, build or CI supply-chain concerns. Out of scope for now: XAMPP, Apache or PHP vulnerabilities themselves (report those upstream), and features that do not exist yet (repair, live inspection).

## Supported versions

Only the latest commit on the default branch. No releases exist yet.
