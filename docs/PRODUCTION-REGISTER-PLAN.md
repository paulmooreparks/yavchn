# Taking the removal register to production: plan

This plan covers the three steps that put the removal register (DESIGN.md, "Removal register") on production, written on 30 November 2026 for Paul to decide as one decision. Nothing in it has been done. The register's code is on `main` at cfcebbb and was tested on beta (docs/REMOVAL-REGISTER-BETA.md). Production still runs the image that was copied to the Linode server on 6 November, with its 10 removals in its database, and those match the register line for line.

The server's address, its folders, the tunnel and the account IDs are in the private hosting handoff, in the register's repository, and are left out of this file on purpose. No value of a token or a setting appears here, and none is to be printed, pasted or committed while the plan is carried out.

## The decision

Paul is asked to approve four things together (Table 1). The second and third are choices with a recommendation; the others are yes or no.

**Table 1** *What Paul Decides*

| Question | Recommendation | Why |
| --- | --- | --- |
| Does production get its own read-only token? | Yes, a new token under the same read-only Gitea user beta uses | Either instance's token can then be revoked without touching the other |
| Is the published image public or private? | Public | The repository is public and the image holds only the compiled program, so nothing is disclosed, and the server then pulls with no credential to keep |
| What is the first release called? | `v1.0.0` | YAVCHN has no tags yet, and the server should pull an exact tag |
| May the deploy go ahead once the first two steps are checked? | Yes, at a time Paul picks | The site is down for about a minute while the database is copied |

## Step 1: production's token and settings

Production needs the same two settings beta has: the register's address, which reads the register's `main`, and a read-only token. Without both, the new code logs a warning and keeps only the removals stored in the database, so this step comes before the deploy. The settings can be added while the current image runs, because that image ignores them.

**Table 2** *Step 1, Production's Token and Settings*

| Part | Detail |
| --- | --- |
| Paul does | Creates a second token under the read-only Gitea user, with read access to repositories and nothing else. Adds `YAVCHN_REMOVALS_URL` and `YAVCHN_REMOVALS_TOKEN` to the private `app.env` on the server, after copying that file to a dated backup beside it. The address is the one in `.env.beta` on the workstation. |
| Claude does | Gives Paul the check command below. Touches nothing on the server. |
| Check | On the server, a command reads both values from `app.env` and prints only the HTTP status and the number of lines fetched. The expected result is 200 and 13 lines, of which 10 are removals. A count by name, `grep -c '^YAVCHN_REMOVALS_' app.env`, gives 2. |
| Roll back | Restore the dated copy of `app.env`. Revoke the token in Gitea. |

The check command prints no value:

```bash
url=$(sudo grep '^YAVCHN_REMOVALS_URL=' app.env | cut -d= -f2-)
tok=$(sudo grep '^YAVCHN_REMOVALS_TOKEN=' app.env | cut -d= -f2-)
curl -s -o /tmp/register.txt -w 'status %{http_code}\n' -H "Authorization: token $tok" "$url"
echo "lines $(wc -l < /tmp/register.txt), removals $(grep -vc '^#' /tmp/register.txt)"
rm /tmp/register.txt
```

Compose reads `app.env` in raw format, so the two lines are written plainly, with no quotes around the values.

## Step 2: the release path

Production cannot be built on the server or with `build.ps1` any more, and its Compose file has `pull_policy: never` and a fixed tag for an image that was loaded by hand. The engine behind parkscomputing.com already has the model to copy: a workflow that runs the tests and then pushes an image to GitHub's container registry when a `v*` tag is pushed, so that a release is a tag and a rollback is the tag before it.

For YAVCHN the workflow is `.github/workflows/image.yml`, the same as the engine's with three differences. It sets up Go from `go.mod` and runs `go vet ./...` and `go test ./...` before it builds. It builds from the repository's root with the existing `Dockerfile`. It publishes to `ghcr.io/paulmooreparks/yavchn`, tagged with the release tag and with `sha-` and the commit. The browser tests and the forbidden-terms guard skip themselves on the runner, since neither Playwright nor the private list is there; both still run on the workstation before every push.

**Table 3** *Step 2, the Release Path*

| Part | Detail |
| --- | --- |
| Claude does | Opens a pull request that adds the workflow and replaces the production section of the README and of `build.ps1`'s comments with the new procedure. `build.ps1` keeps its beta target and refuses the production one. After the merge and on Paul's word, tags `main` as `v1.0.0` and pushes the tag, which goes through the terms check like any push. |
| Paul does | Merges that pull request, or has the director do it. After the first image is published, sets the package's visibility to public in GitHub's package settings, because a new package starts private. Edits `compose.yml` on the server as below. |
| Check | The workflow's run is green. From the workstation, `docker manifest inspect ghcr.io/paulmooreparks/yavchn:v1.0.0` succeeds without signing in, which proves the server can pull it. The image's revision label is the tagged commit. |
| Roll back | Nothing on the server has changed until `compose.yml` is edited. A bad image is never deleted or retagged; the next tag replaces it. |

The change to `compose.yml` on the server is two lines of the application service, after a dated copy of the file is made:

```yaml
    image: ghcr.io/paulmooreparks/yavchn:v1.0.0
    pull_policy: missing
```

The fixed tag stays fixed, so the server never moves to a new release by accident; a release is an edit to that one line. `pull_policy: missing` pulls the tag once and then uses the local copy. The tunnel service and everything else in the file stay as they are.

If Paul prefers a private image, the server also needs a GitHub token with permission to read packages, entered once with `docker login ghcr.io` under the account that runs Compose. That is one more secret on the server with its own expiry, which is the cost the recommendation avoids.

## Step 3: the deploy

The deploy replaces the image and nothing else. The new code adds one table to the database and drops none, so the image production runs now can still open the database afterwards.

**Table 4** *Step 3, the Deploy*

| Part | Detail |
| --- | --- |
| Paul does | On the server, in the deployment folder: stops the application service, copies the database file and any `-wal` and `-shm` files beside it out of the data volume into a dated backup folder, and records the copy's checksum. Runs `docker compose pull` for the application service, then `docker compose up -d` for it. Reads the application's last log lines and runs `takedown list` in the container. Tells the lead when it is up. |
| Claude does | From the workstation, runs the public checks against production, the same script that checked beta, and reports counts and status codes only. |
| Check, on the server | The log has one "removal register applied" line with 10 removals and no error line. `takedown list` says the register in force is from the repository, with 10 lines. |
| Check, in public | 8 of 8 removed items return 410 with `noindex` and `no-store` on their story page, window and discussion. The removed author's profile and replies return 410. The removed article shows the neutral notice. The surrounding discussions load without a removed name. The sign-in page and an ordinary story work. The legacy hostname still redirects. |
| Roll back | Restore the dated copy of `compose.yml`, which names the image production runs now, still present on the server, and run `docker compose up -d` again. The database does not need restoring for that. The backup is for the case where the database itself is damaged; restoring it means stopping the service, copying the files back and starting again. |

On first start the register takes over from the database's own removals. Three outcomes are possible, and all three leave every removal in force (Table 5).

**Table 5** *What the First Start Does*

| Situation | What YAVCHN does | What Paul sees |
| --- | --- | --- |
| The token and address work, and the register has all 10 removals | Applies the register; from then on the repository's version is in force | "removal register applied", 10 removals |
| The token or address is wrong, or Gitea is unreachable | Keeps the 10 removals from the database and tries again every five minutes | An error line with the HTTP status or the network error |
| The register lacks a removal the database has | Refuses the register and keeps the 10 removals from the database | An error line that gives the number missing |

## The order for Paul

Each line is one sitting. Nothing after a line starts until its check has passed.

1. Decide Table 1.
2. Create production's token, add the two settings to `app.env`, and run the check command (Step 1).
3. Merge the workflow's pull request and give the word for the `v1.0.0` tag (Step 2).
4. When the image is published, make the package public and confirm the manifest check passed.
5. At a time of his choosing, edit `compose.yml`, back up the database, pull and start (Step 3).
6. Read the log and `takedown list`, then tell the lead, so the public checks can run.
7. Read the report and either accept the deploy or roll back.

## Risks

**Table 6** *Risks and What Limits Them*

| Risk | What limits it |
| --- | --- |
| The image production runs now was copied from the old machine, so the commit it was built from is not proven. The deploy may therefore change more than the register. | The site it serves has matched `main` before the register in every check so far, including the PUDL release it loads. The public checks cover sign-in and ordinary reading, and the rollback is one edit. |
| The tests run on a GitHub runner for the first time. A test that depends on the workstation would fail there and publish nothing. | The workflow can be run by hand before any tag, which shows the result without a release. |
| The site is down while the database is copied. | The database was about 200 KB at the move and the copy takes seconds; the stop and start take about a minute in all. |
| A wrong value is typed into `app.env`. | The check command in Step 1 proves both values before the deploy, and a wrong token leaves the stored removals in force. |
| Once the repository's version is in force, a register that loses a line lifts that removal. | Every change to the register is a pull request Paul merges. |
| The new code fetches the register before it listens, so an unreachable Gitea delays a start. | The fetch gives up after 15 seconds and the stored removals apply. |
| Account sign-in, email links and passkeys have not been retested on the server since the move. | They are worth one pass by Paul after the deploy; the plan does not change them. |

Encrypted off-server backups of production's database, which the hosting handoff lists as open, are not part of this plan. The backup in Step 3 stays on the server and protects only this deploy.
