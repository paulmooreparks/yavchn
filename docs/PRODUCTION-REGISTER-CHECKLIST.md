# Taking the removal register to production: Paul's checklist

This checklist is the part of docs/PRODUCTION-REGISTER-PLAN.md that Paul carries out himself on the production server, in order, at a time he picks. Everything before it is done: the release `v1.0.0` is published and can be pulled without signing in (Table 1). Nothing on the server has changed yet.

The server's address and its deployment folder are in the private hosting handoff. Every command below runs in that folder. No command prints a token or a setting's value, and nothing printed here should be pasted anywhere except the counts and status codes the checks ask for.

**Table 1** *The Release to Deploy*

| Item | Value |
| --- | --- |
| Image | `ghcr.io/paulmooreparks/yavchn:v1.0.0` |
| Digest | `sha256:c9b8724b0b87994ba017c2e0d1a1160f70a57face67bfb4afce9b3b50f3d6ad4` |
| Built from | Commit 5e7b238 on `main`, tagged `v1.0.0` |
| Visibility | Public; the manifest was read from the workstation without signing in on 30 November 2026 |

*Note.* The same image also has the tags `sha-5e7b238` and `latest`. The server uses only `v1.0.0`.

Steps 3 to 6 below can be run as one script, `deploy/production-register.sh`, which Paul asked for on 30 November 2026. It does the same things in the same order, prints each step, stops before anything changes if a check fails, and puts `compose.yml` back and starts the old image if anything fails after the edit. Run it with `--dry-run` first, which does every check and changes nothing. The steps stay written out here as the record of what the script does and as the way to do it by hand.

## 1. Create production's token

In Gitea, sign in as the read-only user that beta's token belongs to, and create a second access token named for production, with read access to repositories and no other permission. Copy it once; it goes only into `app.env` in the next step.

## 2. Add the two settings

Make a dated copy of `app.env`, then add two lines at the end of the file with an editor. The address is the same one `.env.beta` has on the workstation. Write both lines plainly, with no quotes, because Compose reads this file in raw format.

```bash
sudo cp -p app.env app.env.bak-$(date +%Y%m%d)
sudoedit app.env
```

```
YAVCHN_REMOVALS_URL=<the register's address, as in .env.beta>
YAVCHN_REMOVALS_TOKEN=<the new token>
```

Check both values without printing them:

```bash
sudo grep -c '^YAVCHN_REMOVALS_' app.env
url=$(sudo grep '^YAVCHN_REMOVALS_URL=' app.env | cut -d= -f2-)
tok=$(sudo grep '^YAVCHN_REMOVALS_TOKEN=' app.env | cut -d= -f2-)
curl -s -o /tmp/register.txt -w 'status %{http_code}\n' -H "Authorization: token $tok" "$url"
echo "lines $(wc -l < /tmp/register.txt), removals $(grep -vc '^#' /tmp/register.txt)"
rm /tmp/register.txt; unset url tok
```

The expected output is `2`, then `status 200`, then `lines 13, removals 10`. Stop here if any of the three differs. The running site is unaffected by this step, because its image ignores the two settings.

## 3. Confirm the image can be pulled

```bash
sudo docker pull ghcr.io/paulmooreparks/yavchn:v1.0.0
sudo docker image inspect --format '{{index .RepoDigests 0}}' ghcr.io/paulmooreparks/yavchn:v1.0.0
```

The second command must print the image's name followed by `@` and the digest in Table 1. This only downloads the image; the site keeps running the old one. If the pull is refused, the package's visibility has changed: open https://github.com/users/paulmooreparks/packages/container/yavchn/settings, and under "Danger Zone" choose "Change visibility" and "Public".

## 4. Edit two lines of compose.yml

Make a dated copy, then change two lines of the `yavchn` service. Nothing else in the file changes, and the `tunnel` service is left alone.

```bash
sudo cp -p compose.yml compose.yml.bak-$(date +%Y%m%d)
sudoedit compose.yml
```

**Table 2** *The Two Lines of the yavchn Service*

| Before | After |
| --- | --- |
| `    image: yavchn:migration-` followed by 12 characters | `    image: ghcr.io/paulmooreparks/yavchn:v1.0.0` |
| `    pull_policy: never` | `    pull_policy: missing` |

*Note.* The 12 characters are part of the migration image's ID, which this public file does not repeat. The line is the only one in the file that starts with `image: yavchn:`.

Check the edit before going on. The first command must print exactly the two "After" lines, and the second must print nothing but those two lines changed:

```bash
sudo grep -n -E '^\s+(image: ghcr|pull_policy:)' compose.yml
sudo diff compose.yml.bak-$(date +%Y%m%d) compose.yml
sudo docker compose config --quiet && echo "compose file is valid"
```

## 5. Back up the database, then start the new image

The site is down from the first command to the last, about a minute.

```bash
stamp=$(date +%Y%m%d-%H%M)
sudo docker compose stop yavchn
data=$(sudo docker volume inspect -f '{{.Mountpoint}}' yavchn-data)
sudo mkdir -p backups/$stamp
sudo cp -a "$data"/. backups/$stamp/
sudo sh -c "cd backups/$stamp && sha256sum yavchn.db* | tee SHA256SUMS && ls -ln"
sudo docker compose up -d yavchn
```

The copy is taken from the data volume's own folder while the service is stopped, so it is a whole and consistent database, and `cp -a` keeps the files' owner. The backup folder must hold `yavchn.db` with a size above zero, owned by user and group 65532, and `SHA256SUMS` beside it. If the copy fails, run `sudo docker compose up -d yavchn` only after restoring `compose.yml` from its copy (step 7), so the site comes back on the old image.

## 6. Check the start

```bash
sudo docker compose ps yavchn
sudo docker compose logs --since 10m yavchn | grep -E 'removal register|"level":"ERROR"'
sudo docker compose exec yavchn /yavchn takedown list | head -1
sudo docker compose exec yavchn /yavchn takedown list | grep -vc '^#'
curl --max-time 10 -fsS -o /dev/null -w 'HTTP %{http_code}\n' -H 'Host: yavchn.com' http://127.0.0.1:8080/hn/
```

**Table 3** *What the Start Should Show*

| Command | Expected |
| --- | --- |
| `ps` | The service is running, on the `v1.0.0` image |
| The log | One line saying "removal register applied" with `"removals":10`, and no ERROR line |
| `takedown list`, first line | "The removal register in force (from the repository)." |
| `takedown list`, count | 10 |
| `curl` | HTTP 200 |

*Note.* If the log has an error about the register instead, the site is still safe: it keeps the 10 removals stored in its database and tries the register again every five minutes. "made from this database's old exclusions" on the first line of `takedown list` means the same thing. Report the error's text, which has no token in it, and do not roll back for that alone.

Then tell the Web Team Lead that production is up. Claude runs the public checks from the workstation and reports counts and status codes only (Table 4).

**Table 4** *Public Checks After the Deploy*

| Check | Expected |
| --- | --- |
| Removed items: story page, window and discussion | 8 of 8 each return 410 with `noindex` and `no-store` |
| Removed author: profile and replies | 1 of 1 each return 410 |
| Removed article through the reader | The neutral notice with `noindex` and no archive link |
| Surrounding discussions | 7 of 7 load with other authors' comments and no removed name; the 1 story the removed author wrote returns 410 |
| Sign-in page, front page, one ordinary story | All work |
| The `www` and legacy hostnames | Still redirect to the main site |

Paul's own pass afterwards is worth five minutes: sign in with GitHub and with a passkey, and open a pinned story. Those have not been retested on this server since the move.

## 7. Roll back, if needed

Rolling back is one file and one command. The old image is still on the server, and the new code added one table to the database and dropped none, so the old image opens the database as it is.

```bash
sudo cp -p compose.yml.bak-$(date +%Y%m%d) compose.yml
sudo docker compose up -d yavchn
sudo docker compose ps yavchn
```

That restores the two "Before" lines of Table 2. If the rollback happens on a later day than the edit, use the copy's real name in place of the dated one. The two settings in `app.env` can stay, since the old image ignores them.

Restoring the database is needed only if the database itself is damaged, which this deploy does not make likely. In that case stop the service, check the backup against `SHA256SUMS`, copy its files back into the volume's folder, and start the service:

```bash
sudo docker compose stop yavchn
data=$(sudo docker volume inspect -f '{{.Mountpoint}}' yavchn-data)
sudo sh -c "cd backups/<stamp> && sha256sum -c SHA256SUMS"
sudo rm -f "$data"/yavchn.db-wal "$data"/yavchn.db-shm
sudo cp -a backups/<stamp>/yavchn.db* "$data"/
sudo docker compose up -d yavchn
```

Any account change made between the backup and the restore is lost, so this is a last resort and worth a word with the Web Team Lead first.

## Afterwards

Keep the backup folder, both dated copies and the migration image until the next release has been deployed and checked. Later releases repeat steps 3 to 6 with the new tag, and the tag before it is the rollback.
