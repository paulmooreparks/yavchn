#!/usr/bin/env bash
# Deploy release v1.0.0, the first with the removal register, to production.
#
# Run it from the deployment folder on the production server, the one that
# holds compose.yml and app.env (the private hosting handoff says where):
#
#   bash production-register.sh --dry-run    every check, and nothing changes
#   bash production-register.sh              the deploy
#
# It is steps 3 to 6 of docs/PRODUCTION-REGISTER-CHECKLIST.md. Steps 1 and 2,
# the token and the two settings in app.env, are done by hand first.
#
# What it does, in order:
#   1. checks the two register settings by fetching the register;
#   2. checks the release's digest at the registry and pulls the image,
#      while the old site keeps running;
#   3. prepares the two-line edit of compose.yml and validates it;
#   4. copies compose.yml aside and applies the edit;
#   5. stops the site and copies the database, with a checksum;
#   6. starts the new image and waits for it to answer;
#   7. checks the log, the register in force and every removal.
#
# It stops before anything changes if step 1, 2 or 3 fails. If anything
# fails after step 4 it puts compose.yml back, starts the old image and
# says so. It never restores the database by itself; it prints where the
# copy is. Run on a site that is already on the release, it changes nothing
# and repeats the checks.
#
# It never prints a token, a setting's value, an identifier from the
# register or a removed address. Its checks print counts and status codes.
#
# Options:
#   --dry-run       do every check that changes nothing, then stop
#   --skip-public   leave out the request to the public address (rehearsal)
#   --no-sudo       run docker and file commands without sudo (rehearsal)

set -euo pipefail

readonly IMAGE_REPO='ghcr.io/paulmooreparks/yavchn'
readonly IMAGE_TAG='v1.0.0'
readonly IMAGE="${IMAGE_REPO}:${IMAGE_TAG}"
readonly DIGEST='sha256:c9b8724b0b87994ba017c2e0d1a1160f70a57face67bfb4afce9b3b50f3d6ad4'
readonly SERVICE='yavchn'
readonly COMPOSE_FILE='compose.yml'
readonly ENV_FILE='app.env'
readonly OLD_IMAGE_RE='^[[:space:]]+image:[[:space:]]+yavchn:[^[:space:]]+[[:space:]]*$'
readonly OLD_POLICY_RE='^[[:space:]]+pull_policy:[[:space:]]+never[[:space:]]*$'

dry_run=0
skip_public=0
use_sudo=1
for arg in "$@"; do
  case "$arg" in
    --dry-run) dry_run=1 ;;
    --skip-public) skip_public=1 ;;
    --no-sudo) use_sudo=0 ;;
    *) echo "unknown option: $arg" >&2; exit 2 ;;
  esac
done

SUDO=()
if [ "$use_sudo" -eq 1 ] && [ "$(id -u)" -ne 0 ]; then
  SUDO=(sudo)
fi

step_number=0
step() {
  step_number=$((step_number + 1))
  printf '\n== Step %d: %s\n' "$step_number" "$1"
}
say() { printf '   %s\n' "$1"; }

work=''
changed=0        # 1 once compose.yml has been edited
compose_copy=''  # the copy of compose.yml made before the edit
backup_dir=''    # where the database copy is
backup_done=0    # 1 once the database copy is made and checked
rolling_back=0

cleanup() {
  if [ -n "$work" ] && [ -d "$work" ]; then
    rm -rf "$work"
  fi
}
trap cleanup EXIT

run_compose() { "${SUDO[@]}" docker compose "$@"; }

# local_base prints the address the service is published on, as a URL.
local_base() {
  local binding
  binding=$(run_compose port "$SERVICE" 8080 2>/dev/null | head -n 1)
  [ -n "$binding" ] || return 1
  printf 'http://%s' "$binding"
}

# wait_listening waits up to 90 seconds for the front page to answer 200.
wait_listening() {
  local base code tries=0
  while [ "$tries" -lt 45 ]; do
    if base=$(local_base); then
      code=$(curl -s -o /dev/null -m 5 -w '%{http_code}' -H "Host: ${origin_host}" "${base}/hn/" || true)
      if [ "$code" = 200 ]; then
        return 0
      fi
    fi
    tries=$((tries + 1))
    sleep 2
  done
  return 1
}

rollback() {
  rolling_back=1
  printf '\n!! ROLLING BACK: putting %s back and starting the old image.\n' "$COMPOSE_FILE"
  if "${SUDO[@]}" cp -p "$compose_copy" "$COMPOSE_FILE" && run_compose up -d "$SERVICE" && wait_listening; then
    printf '!! ROLLED BACK. The site is on the old image again and answers.\n'
  else
    printf '!! THE ROLLBACK DID NOT FINISH. Put %s back from %s and run: docker compose up -d %s\n' \
      "$COMPOSE_FILE" "$compose_copy" "$SERVICE"
  fi
  if [ "$backup_done" -eq 1 ]; then
    printf '!! The database copy is in %s. It was not restored; restoring it is a manual last resort.\n' "$backup_dir"
  else
    printf '!! The failure came before the database was copied, and the database was not touched.\n'
  fi
}

# fail reports a failure. After compose.yml has been edited it rolls back.
fail() {
  printf '\n!! FAILED: %s\n' "$1" >&2
  if [ "$changed" -eq 1 ] && [ "$rolling_back" -eq 0 ]; then
    rollback
  elif [ "$changed" -eq 0 ]; then
    printf '!! Nothing was changed.\n' >&2
  fi
  exit 1
}
trap 'fail "a command failed at line $LINENO"' ERR
trap 'fail "interrupted"' INT TERM
set -E

# setting prints one setting's value from app.env, which is in raw format.
setting() {
  "${SUDO[@]}" grep -m 1 "^$1=" "$ENV_FILE" | cut -d= -f2- | tr -d '\r'
}

# fetch requests a path of the service and leaves the status, the headers
# and the body in $work for the caller.
fetch() {
  curl -s -m 40 -o "$work/body" -D "$work/headers" -w '%{http_code}' \
    -H "Host: ${origin_host}" "$@" > "$work/status" || echo 000 > "$work/status"
}
# lacks is true only when grep ran and found nothing. A grep that could not
# run is not proof that something is absent, so it counts as a failure.
lacks() {
  local rc=0
  grep -q "$@" || rc=$?
  [ "$rc" -eq 1 ]
}
# no_removed_name is true when the body shows no removed account's name, in
# any letter case. Both sides are lower-cased first, so grep compares fixed
# strings exactly.
no_removed_name() {
  [ -s "$work/names" ] || return 0
  tr '[:upper:]' '[:lower:]' < "$work/body" > "$work/body.lower"
  lacks -F -f "$work/names" "$work/body.lower"
}
is_gone() {
  [ "$(cat "$work/status")" = 410 ] &&
    grep -qi '^x-robots-tag:[[:space:]]*noindex' "$work/headers" &&
    grep -qi '^cache-control:[[:space:]]*no-store' "$work/headers" &&
    no_removed_name
}

# ---------------------------------------------------------------------------

step 'Preconditions'
[ -f "$COMPOSE_FILE" ] || fail "there is no $COMPOSE_FILE here; run this from the deployment folder"
[ -f "$ENV_FILE" ] || fail "there is no $ENV_FILE here; run this from the deployment folder"
for tool in docker curl sha256sum awk sed grep diff; do
  command -v "$tool" > /dev/null || fail "$tool is not installed"
done
run_compose config --quiet || fail "$COMPOSE_FILE is not a valid Compose file as it stands"
work=$(mktemp -d)
chmod 700 "$work"

old_image_lines=$("${SUDO[@]}" grep -cE "$OLD_IMAGE_RE" "$COMPOSE_FILE" || true)
old_policy_lines=$("${SUDO[@]}" grep -cE "$OLD_POLICY_RE" "$COMPOSE_FILE" || true)
new_image_lines=$("${SUDO[@]}" grep -cE "^[[:space:]]+image:[[:space:]]+${IMAGE}[[:space:]]*\$" "$COMPOSE_FILE" || true)
if [ "$new_image_lines" -eq 1 ] && [ "$old_image_lines" -eq 0 ]; then
  state='deployed'
  say "$COMPOSE_FILE already names $IMAGE, so nothing will be changed and the checks are repeated."
elif [ "$old_image_lines" -eq 1 ] && [ "$old_policy_lines" -eq 1 ] && [ "$new_image_lines" -eq 0 ]; then
  state='old'
  say "$COMPOSE_FILE names the old image on one line and has one 'pull_policy: never' line."
else
  fail "$COMPOSE_FILE is in neither the old nor the deployed state (old image lines: $old_image_lines, 'pull_policy: never' lines: $old_policy_lines, release lines: $new_image_lines)"
fi

origin=$(setting YAVCHN_PUBLIC_ORIGIN || true)
[ -n "$origin" ] || fail "YAVCHN_PUBLIC_ORIGIN is not in $ENV_FILE"
origin_host=${origin#*://}
origin_host=${origin_host%%/*}
[ -n "$(run_compose ps -aq "$SERVICE")" ] || fail "the $SERVICE service has no container"
wait_listening || fail "the site does not answer on its local address before the deploy"
say 'The site answers on its local address.'
if [ "$dry_run" -eq 1 ]; then
  say 'This is a dry run: every check runs and nothing is changed.'
fi

step 'Register settings'
url_count=$("${SUDO[@]}" grep -c '^YAVCHN_REMOVALS_URL=' "$ENV_FILE" || true)
token_count=$("${SUDO[@]}" grep -c '^YAVCHN_REMOVALS_TOKEN=' "$ENV_FILE" || true)
say "Address lines: $url_count. Token lines: $token_count."
if [ "$url_count" -ne 1 ] || [ "$token_count" -ne 1 ]; then
  fail "$ENV_FILE must have exactly one address line and one token line"
fi
# The token goes to curl on standard input, so it is never an argument that
# another user could see in the process list.
register_status=$(printf 'header = "Authorization: token %s"\nurl = "%s"\n' \
  "$(setting YAVCHN_REMOVALS_TOKEN)" "$(setting YAVCHN_REMOVALS_URL)" |
  curl -s -m 30 -K - -o "$work/register" -w '%{http_code}' || true)
say "Fetching the register: status $register_status."
[ "$register_status" = 200 ] || fail 'the register could not be fetched with the settings in app.env'
tr -d '\r' < "$work/register" | awk 'NF && $1 !~ /^#/' > "$work/lines"
register_count=$(wc -l < "$work/lines" | tr -d ' ')
unknown_count=$(awk '!(($1=="item"||$1=="author") && NF==3) && !(($1=="article"||$1=="host"||$1=="article-hash") && NF==2)' "$work/lines" | wc -l | tr -d ' ')
say "The register has $register_count removals: $(awk '{print $1}' "$work/lines" | sort | uniq -c | awk '{printf "%s%s %s", sep, $1, $2; sep=", "}')."
[ "$register_count" -gt 0 ] || fail 'the register is empty'
[ "$unknown_count" -eq 0 ] || fail "the register has $unknown_count lines this script cannot read"
awk '$1=="author" {print tolower($3)}' "$work/lines" > "$work/names"

if [ "$state" = 'old' ]; then
  # The old image keeps its removals in the database and lists them with
  # three commands. The register must have at least as many, or the new
  # image would refuse it and keep the database's.
  database_count=$( { run_compose exec -T "$SERVICE" /yavchn takedown list
                      run_compose exec -T "$SERVICE" /yavchn takedown author list
                      run_compose exec -T "$SERVICE" /yavchn takedown item list; } | awk 'NF' | wc -l | tr -d ' ')
  say "The database holds $database_count removals."
  [ "$register_count" -ge "$database_count" ] || fail 'the register has fewer removals than the database'
fi

step 'Release image'
registry_token=$(curl -s -m 20 "https://ghcr.io/token?scope=repository:${IMAGE_REPO#ghcr.io/}:pull" |
  sed -n 's/.*"token":"\([^"]*\)".*/\1/p')
[ -n "$registry_token" ] || fail 'the registry gave no anonymous token'
registry_digest=$(printf 'header = "Authorization: Bearer %s"\n' "$registry_token" |
  curl -s -m 20 -K - -I \
    -H 'Accept: application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json' \
    "https://ghcr.io/v2/${IMAGE_REPO#ghcr.io/}/manifests/${IMAGE_TAG}" |
  tr -d '\r' | awk 'tolower($1)=="docker-content-digest:" {print $2}')
say "The registry's digest for $IMAGE_TAG matches the expected one: $([ "$registry_digest" = "$DIGEST" ] && echo yes || echo NO)."
[ "$registry_digest" = "$DIGEST" ] || fail "the registry's digest for $IMAGE_TAG is not the expected one"
if [ "$dry_run" -eq 1 ] && [ "$state" = 'old' ]; then
  say "Would pull $IMAGE (not done in a dry run)."
else
  "${SUDO[@]}" docker pull --quiet "$IMAGE" > /dev/null
  "${SUDO[@]}" docker image inspect --format '{{join .RepoDigests "\n"}}' "$IMAGE" > "$work/digests"
  grep -qxF "${IMAGE_REPO}@${DIGEST}" "$work/digests" || fail 'the pulled image does not have the expected digest'
  say 'The image is on this machine with the expected digest.'
fi

if [ "$state" = 'old' ]; then
  step "The two-line edit of $COMPOSE_FILE"
  "${SUDO[@]}" cat "$COMPOSE_FILE" > "$work/compose.old"
  sed -E \
    -e "s#^([[:space:]]+)image:[[:space:]]+yavchn:[^[:space:]]+[[:space:]]*\$#\\1image: ${IMAGE}#" \
    -e "s#^([[:space:]]+)pull_policy:[[:space:]]+never[[:space:]]*\$#\\1pull_policy: missing#" \
    "$work/compose.old" > "$work/compose.new"
  changed_lines=$(diff "$work/compose.old" "$work/compose.new" | grep -c '^>' || true)
  say "Lines the edit changes: $changed_lines."
  [ "$changed_lines" -eq 2 ] || fail 'the edit would not change exactly two lines'
  grep -qE "^[[:space:]]+image: ${IMAGE}\$" "$work/compose.new" || fail 'the edited file does not name the release'
  grep -qE '^[[:space:]]+pull_policy: missing$' "$work/compose.new" || fail "the edited file does not say 'pull_policy: missing'"
  # Validate the edited file where it will live, so its relative paths
  # resolve, under a name Compose does not pick up by itself.
  candidate="${COMPOSE_FILE}.candidate.$$"
  "${SUDO[@]}" cp "$work/compose.new" "$candidate"
  if run_compose -f "$candidate" config --quiet; then
    "${SUDO[@]}" rm -f "$candidate"
  else
    "${SUDO[@]}" rm -f "$candidate"
    fail 'the edited file is not a valid Compose file'
  fi
  say 'The edited file is a valid Compose file.'

  if [ "$dry_run" -eq 1 ]; then
    printf '\n== Dry run finished. Every check passed and nothing was changed.\n'
    printf '   A real run would now copy %s, apply the edit, stop the site, copy the database, start %s and check it.\n' "$COMPOSE_FILE" "$IMAGE_TAG"
    exit 0
  fi

  step "Copy $COMPOSE_FILE and apply the edit"
  stamp=$(date +%Y%m%d-%H%M%S)
  compose_copy="${COMPOSE_FILE}.bak-${stamp}"
  [ ! -e "$compose_copy" ] || fail "$compose_copy already exists"
  "${SUDO[@]}" cp -p "$COMPOSE_FILE" "$compose_copy"
  say "The old file is kept as $compose_copy."
  changed=1
  # cat into the file, so it keeps its owner and mode.
  "${SUDO[@]}" tee "$COMPOSE_FILE" < "$work/compose.new" > /dev/null
  say 'The edit is applied. The old site is still running.'

  step 'Stop the site and copy the database'
  old_container=$(run_compose ps -aq "$SERVICE" | head -n 1)
  backup_dir="backups/${stamp}"
  "${SUDO[@]}" mkdir -p "$backup_dir"
  run_compose stop "$SERVICE"
  say 'The site is stopped.'
  # docker cp reads the data volume through the stopped container, and -a
  # keeps the files' owner.
  "${SUDO[@]}" docker cp -a "${old_container}:/data/." "$backup_dir/"
  "${SUDO[@]}" test -s "$backup_dir/yavchn.db" || fail 'the database copy is missing or empty'
  [ "$("${SUDO[@]}" head -c 15 "$backup_dir/yavchn.db")" = 'SQLite format 3' ] || fail 'the database copy is not an SQLite database'
  "${SUDO[@]}" sh -c "cd '$backup_dir' && sha256sum yavchn.db* > SHA256SUMS"
  backup_done=1
  say "The database is copied to $backup_dir ($("${SUDO[@]}" sh -c "wc -c < '$backup_dir/yavchn.db'" | tr -d ' ') bytes), with SHA256SUMS beside it."

  step "Start $IMAGE_TAG"
  run_compose up -d "$SERVICE"
  wait_listening || fail 'the new image did not answer within 90 seconds'
  say 'The new image answers on its local address.'
else
  if [ "$dry_run" -eq 1 ]; then
    say 'This is a dry run on a site that is already deployed; the checks below change nothing.'
  fi
fi

step 'The running service'
running_image=$("${SUDO[@]}" docker inspect --format '{{.Config.Image}}' "$(run_compose ps -q "$SERVICE" | head -n 1)")
say "The service runs the release image: $([ "$running_image" = "$IMAGE" ] && echo yes || echo NO)."
[ "$running_image" = "$IMAGE" ] || fail 'the service is not running the release image'
applied=$(run_compose logs --no-log-prefix "$SERVICE" 2>&1 | grep -c '"msg":"removal register applied"' || true)
register_errors=$(run_compose logs --no-log-prefix "$SERVICE" 2>&1 | grep -c '"level":"ERROR","msg":"removal register"' || true)
in_force_source=$(run_compose exec -T "$SERVICE" /yavchn takedown list | head -n 1 | tr -d '\r')
in_force_count=$(run_compose exec -T "$SERVICE" /yavchn takedown list | tr -d '\r' | awk 'NF && $1 !~ /^#/' | wc -l | tr -d ' ')
say "Log: 'removal register applied' lines $applied, register error lines $register_errors."
say "Register in force: $in_force_count removals; from the repository: $(case "$in_force_source" in *'from the repository'*) echo yes ;; *) echo NO ;; esac)."
[ "$in_force_count" -ge "$register_count" ] || fail "only $in_force_count removals are in force, fewer than the register's $register_count"
register_warning=0
case "$in_force_source" in
  *'from the repository'*) ;;
  *) register_warning=1 ;;
esac

step 'Every removal, on the local address'
base=$(local_base)
checked=0; passed=0
while read -r kind source value; do
  case "$kind" in
    item)
      discussion="/api/discussion?id=${value}"
      [ "$source" = hn ] || discussion="/api/discussion?source=${source}&id=${value}"
      for path in "/story/${source}/${value}" "/window/${source}-${value}" "$discussion"; do
        fetch "${base}${path}"; checked=$((checked + 1))
        if is_gone; then passed=$((passed + 1)); fi
      done ;;
    author)
      paths=("/user/${source}/${value}")
      [ "$source" != hn ] || paths+=("/api/replies?u=${value}")
      for path in "${paths[@]}"; do
        fetch "${base}${path}"; checked=$((checked + 1))
        if is_gone; then passed=$((passed + 1)); fi
      done ;;
  esac
done < "$work/lines"
say "Removed items and authors: $passed of $checked requests return 410 with noindex and no-store, and no removed name."
articles=0; articles_ok=0
while read -r kind address _; do
  [ "$kind" = article ] || continue
  articles=$((articles + 1))
  fetch -G --data-urlencode "url=${address}" "${base}/api/article"
  if [ "$(cat "$work/status")" = 200 ] && grep -q 'not available in YAVCHN' "$work/body" &&
     grep -qi '^x-robots-tag:[[:space:]]*noindex' "$work/headers" && lacks 'archive\.org' "$work/body"; then
    articles_ok=$((articles_ok + 1))
  fi
done < "$work/lines"
say "Removed articles: $articles_ok of $articles show the neutral notice with noindex and no archive link."
fetch "${base}/account"
account_status=$(cat "$work/status")
say "Sign-in page: status $account_status."
[ "$passed" -eq "$checked" ] || fail 'a removed item or author is not hidden'
[ "$articles_ok" -eq "$articles" ] || fail 'a removed article is not hidden'
[ "$account_status" = 200 ] || fail 'the sign-in page does not answer 200'

if [ "$skip_public" -eq 1 ]; then
  say 'The public address was not checked (--skip-public).'
else
  step 'The public address'
  public_status=000; tries=0
  while [ "$tries" -lt 20 ]; do
    public_status=$(curl -s -o /dev/null -m 15 -w '%{http_code}' "${origin}/hn/" || true)
    [ "$public_status" != 200 ] || break
    tries=$((tries + 1)); sleep 3
  done
  say "Front page at the public address: status $public_status."
  [ "$public_status" = 200 ] || fail 'the public address does not answer 200'
fi

printf '\n== Finished: the site runs %s and every check passed.\n' "$IMAGE"
if [ "$state" = 'old' ]; then
  printf '   Kept for a rollback: %s, the database copy in %s, and the old image.\n' "$compose_copy" "$backup_dir"
  printf '   To roll back by hand: cp -p %s %s && docker compose up -d %s\n' "$compose_copy" "$COMPOSE_FILE" "$SERVICE"
fi
if [ "$register_warning" -eq 1 ]; then
  printf '\n!! WARNING: the register in force is still the one made from the database.\n'
  printf '!! Every removal is in force, so the site was left on the release. The service could not fetch the register;\n'
  printf '!! it tries again every five minutes. Check the log for the register error and tell the Web Team Lead.\n'
  exit 3
fi
