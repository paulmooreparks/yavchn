# Content removal requests

YAVCHN accepts requests concerning its copies of upstream articles, comments and attribution at the contact address in the privacy policy. A request does not change the upstream site. Operators keep correspondence privately, outside the repository, and collect only the verification needed for the action. Reversible public suppression does not require collecting an identity document. Exporting personal data or deleting an account requires the account's existing authentication controls.

## The removal register

Every removal is a line in the removal register, `removals.txt` in the private repository [paul/yavchn-removals](https://git.parkscomputing.com/paul/yavchn-removals) on Paul's Gitea, whose README gives the format. YAVCHN removes content and never edits it, so a comment holding personal data is removed whole. The kinds of line cover Hacker News and Lobsters stories, comments and accounts, and the reader's copies of articles and sites (DESIGN.md, "Removal register"). A username is scoped to its source and matched exactly; it is not evidence that similarly named accounts elsewhere belong to the same person.

Beta and production each fetch the register from `main` at startup and every five minutes, through Gitea's API with a read-only token, so a change merged there applies on both within five minutes and needs no restart and no SSH. A version with a line YAVCHN cannot read is refused whole, and the version in force stays. An author line removes that account's submissions, comments, attribution, profile and replies-watcher output; an item line removes one story or comment whoever wrote it. Neither changes the upstream content or deletes another reader's notes. Removed comments leave their discussion and other people's replies keep their place. The article reader refuses Hacker News and Lobsters pages outright, so it cannot copy a removed discussion as an article. Taking a line out shows the content again.

The command line only reads. `takedown list` prints the register in force, and `takedown author audit hn|lobsters NAME` counts the stored article copies and private account documents that mention an account and prints each copy as an `article-hash` line ready for the register. On beta it runs as `docker exec yavchn-beta /yavchn takedown ...`, and on production, which has run on Linode since 2026-11-06 (see the hosting handoff, `docs/HOSTING-HANDOFF.md` in the private [paul/yavchn-removals](https://git.parkscomputing.com/paul/yavchn-removals) repository), as `sudo docker compose exec -T yavchn /yavchn takedown ...` in `/opt/yavchn`.

## Completing a request

1. Record the request privately with its received date, scope, action and verification outcome. Keep correspondence and verification evidence out of Git, in this repository and in the register's.
2. Check the listed source identifiers upstream and on every public hostname, and choose item, author, article or host lines. Claude drafts the change as a pull request on the register, whose commit message says only what kind of request it answers, and drafts the reply to the requester.
3. Paul approves by merging; Claude never merges. Within five minutes, verify every public hostname, the direct pages, window fragments, discussion endpoints, profiles and search. A removed direct page returns 410. Confirm that unrelated replies remain available.
4. Inspect cached article copies for extracted source pages and the requested identifiers. Do not treat hiding a public page as proof that every stored copy has been erased. Review private saved metadata and quotations separately; do not silently delete other people's notes.
5. Where content was indexed, request removal or refresh through the site's search-engine ownership tools. Do not block crawler access with robots.txt before it can see a removal. A removed direct resource returns 410, `X-Robots-Tag: noindex` and `Cache-Control: no-store`. Search engines control their own refresh timing.
6. Confirm only verified outcomes to the requester. State any remaining scope, such as third-party search caches, upstream originals, quotations by others, backups or previously saved browser copies.

## Restore and retention

The register lives outside the database, so an instance started on a restored database applies the current register at its first fetch, before it serves anything. A restored database from before the register makes its first version from its old exclusion tables, which the repository's version replaces only once it holds every one of them. Keep old backups offline. Apply the published backup-retention policy through the operator's scheduled task; the existence of `prune-backups.ps1` alone does not prove that task runs. Removing live content does not authorize permanent deletion of backups or unrelated account data.

## Remaining policy decisions

YAVCHN should obtain a review of its grounds for republishing full articles and comments. Attribution and an accessible API do not by themselves establish a reproduction licence. The review should also decide whether third-party mirror pages should be excluded from search indexing by default, how quotations and identifying text posted by somebody else should be handled, and which non-Singapore laws apply to this service. This implementation does not decide those legal questions.

References include [Singapore's explanation of deletion requests under the PDPA](https://www.mddi.gov.sg/newsroom/pq-on-provision-for-deletion-of-personal-data-upon-request/), [IPOS guidance on using third-party copyright works](https://www.ipos.gov.sg/about-ip/copyright/ownership-and-commercialisation/) and [Google's removal guidance](https://developers.google.com/search/docs/crawling-indexing/remove-information).
