# Removal register: beta test plan and report outline

This plan covers the first deploy of the removal register (DESIGN.md, "Removal register") to beta.yavchn.com, and the report that goes to Paul for approval afterwards. It was written on 30 November 2026, before the deploy. Production is out of scope and stays untouched until Paul approves.

No identifier from the register appears in this file or in the report. Results are given as counts, status codes and yes or no.

## Before the deploy

Three things must be true first, and each is Paul's to settle (Table 1).

**Table 1** *Conditions for the Beta Deploy*

| Condition | State on 30 November 2026 |
| --- | --- |
| `.env.beta` has `YAVCHN_REMOVALS_URL` and `YAVCHN_REMOVALS_TOKEN`, the token read-only | Neither is present |
| Paul has said whether beta was stopped on purpose on 29 November | Not yet answered |
| Paul has chosen which branch of the register beta reads until the carried-over removals are merged | Not yet answered |

*Note.* The address is Gitea's raw-file address for `removals.txt` in the register's repository, with `?ref=` and the branch's name when the branch is not `main`.

The checks that need no deploy have passed: the full Go suite with the browser tests on, `go vet`, and `check.ps1`.

## Steps on beta

Each step in Table 2 has one expected result. A step that fails stops the run, and beta goes back to the image it had before.

**Table 2** *Beta Test Steps*

| Step | Action | Expected result |
| --- | --- | --- |
| 1 | Record what beta's database holds: `takedown export` in the new image, counted by kind | The counts match what the old `takedown list` commands gave before the deploy |
| 2 | Deploy with `./build.ps1 -Target Beta -AuthEnvFile .env.beta` and read the start-up log | One "removal register applied" line with the expected count, and no error line |
| 3 | Run `takedown list` | It says the register in force is from the repository, with the same count |
| 4 | Request every removed item's story page, window and discussion, and every removed author's profile and replies | Each returns 410 with `X-Robots-Tag: noindex` and `Cache-Control: no-store`, and no removed account name in the body |
| 5 | Request a removed article through the reader | The neutral notice appears with `noindex`, and no archive link |
| 6 | Open the discussions that held removed comments | They load, the other authors' replies are present, and no removed account name appears |
| 7 | Open the sign-in page and one ordinary story | Both work as before |
| 8 | Restart the container with the register's address made unreachable, then repeat step 4 for one item | The removal still applies, from the copy kept in the database, and the log has one fetch error |
| 9 | Restore the address and wait for the next fetch | No new "applied" line, since nothing changed |

*Note.* Steps 4 to 6 read their identifiers from the register's clone on the workstation, in a script kept outside this repository. A live change to the register (a line added and applied within five minutes with no restart) needs a pull request Paul merges, so it is tested with the first real request and not here; the Go test `TestRegisterAppliesWithoutARestart` covers the code path.

If beta reads `main` while the carried-over removals are unmerged, steps 2 and 3 change: the log shows the register refused because it lacks removals the database recorded, `takedown list` says the register in force was made from the database, and steps 4 to 7 must still pass.

## Report outline

The report to Paul is short and has these parts.

1. One paragraph on the outcome: whether beta passed, and what approval is being asked for.
2. A table of the steps above, each with pass or fail and the count it checked.
3. A table of what production needs before it can take the same change: the two settings in its private environment file, the carried-over removals merged after the comparison with production's export, and a release path for the Linode image, which does not exist yet.
4. Limits: what the run did not prove, such as the live change in the note to Table 2 and anything search engines still hold.
5. The decision asked of Paul, with a recommendation.
