# Removal register: beta test plan and report outline

This plan covers the first deploy of the removal register (DESIGN.md, "Removal register") to beta.yavchn.com, and the report that goes to Paul for approval afterwards. It was written on 30 November 2026, before the deploy. Production is out of scope and stays untouched until Paul approves.

No identifier from the register appears in this file or in the report. Results are given as counts, status codes and yes or no.

## Before the deploy

Two things must be true first, and each is Paul's to settle (Table 1). Beta reads the register's `main` branch, which has held the 10 removals carried over from production since they were merged on 30 November 2026, after production's own lists were compared with them and matched.

**Table 1** *Conditions for the Beta Deploy*

| Condition | State on 30 November 2026 |
| --- | --- |
| `.env.beta` has `YAVCHN_REMOVALS_URL` and `YAVCHN_REMOVALS_TOKEN`, the token read-only | Neither is present |
| Paul has said whether beta was stopped on purpose on 29 November | Not yet answered |

*Note.* The address is Gitea's raw-file address for `removals.txt` in the register's repository.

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

## Results of the run on 30 November 2026

Beta passed every step (Table 3). Paul added the two settings and said beta's stop on 29 November was deliberate, so both conditions in Table 1 were met before the deploy. Beta was built from commit 731e5a5 and was left running on the register's `main` with all 10 removals in force.

**Table 3** *Results of the Beta Test Steps*

| Step | Result | What was counted |
| --- | --- | --- |
| 1 | Pass | The database held 10 removals before the deploy: 8 items, 1 author and 1 article, the same as the register |
| 2 | Pass | One "removal register applied" line with 10 removals, and no error line |
| 3 | Pass | The register in force is from the repository, with 10 lines |
| 4 | Pass | 8 of 8 item story pages, 8 of 8 windows and 8 of 8 discussions return 410 with both headers; 1 of 1 author profile and 1 of 1 replies request do the same |
| 5 | Pass | The 1 removed article shows the neutral notice with `noindex` and no archive link |
| 6 | Pass | 7 of 7 surrounding discussions load with other authors' comments (28 to 566 each) and no removed comment or name; the 1 surrounding story the removed author wrote returns 410 |
| 7 | Pass | The sign-in page, the front page and one ordinary story work |
| 8 | Pass, on a copy | With the register unreachable, the removal still applied from the stored copy, with one fetch error in the log |
| 9 | Pass, on a copy | With the register reachable again and unchanged, there was no new "applied" line |

*Note.* Steps 1 to 7 ran against beta.yavchn.com. Steps 8 and 9 and the cases in Table 4 ran in a scratch container on the workstation, with the same image, a copy of beta's database from before the deploy and a register served from a local file, so that neither beta nor the register's repository was changed to test a failure. Beta's database was backed up first, to `~/.yavchn/backups/beta-20261130-before-register`, and the image beta ran before is kept as `yavchn:beta-before-register-20261130`.

**Table 4** *Further Cases Run in the Scratch Container*

| Case | Result |
| --- | --- |
| A database with its old removals meets a register that lacks 1 of them | Refused with an error that gives the count; the 10 old removals stayed in force and the dropped item still returned 410 |
| The same database meets the full register | Applied; the register in force became the repository's |
| A register with one line of an unknown kind | Refused whole, with the line's number; the 10 removals stayed in force |
| A register without one line, after the repository's version is in force | Applied with 9 lines, and 10 again when the line returned |
| A Lobsters item and a Lobsters author added | Applied; the story's page, window and discussion and the author's profile returned 410, and a thread of 5 comments showed the other 4 without the author's name |

*Note.* The fourth case is the register working as designed: once the repository's version is in force, removing a line lifts that removal, which is why Paul merges every change. Only the takeover from a database's old removals refuses a shorter register. The Lobsters case used a live story and commenter chosen at the time, and the test files were deleted afterwards.

The run showed one thing worth knowing. YAVCHN fetches the register before it starts listening, so with the register unreachable the scratch container took about four seconds longer to start. The fetch's time limit is 15 seconds, which is the longest a start can be held up.

## Report outline

The report to Paul is short and has these parts.

1. One paragraph on the outcome: whether beta passed, and what approval is being asked for.
2. A table of the steps above, each with pass or fail and the count it checked.
3. A table of what production needs before it can take the same change: the two settings in its private environment file and a release path for the Linode image, which does not exist yet.
4. Limits: what the run did not prove, such as the live change in the note to Table 2 and anything search engines still hold.
5. The decision asked of Paul, with a recommendation.
