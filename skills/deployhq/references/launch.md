# Launch Reference (`dhq launch`)

One command that takes a project folder from nothing to a live URL on DeployHQ's
own infrastructure — **Static Hosting** (Cloudflare-backed) or a **Managed VPS**
(DeployHQ-provisioned DigitalOcean droplet). It runs: auth → framework detection
→ beta enrollment (if needed) → repo check → target selection → project/server
creation → provisioning → deploy → prints the live URL → saves `.deployhq.toml`.

`dhq launch` is one option for first-time setup, for when the person has chosen
DeployHQ hosting and wants it done in one go. It is not the default way to set up
DeployHQ, and it does not apply to the person's own servers. Use `dhq deploy` for
subsequent deploys once `.deployhq.toml` exists (launch writes it).

## Before running it

A single `dhq launch` run can, in order:

1. enroll the account in the managed-resources beta,
2. create a DeployHQ project,
3. connect the repository (for a private repository, this gives DeployHQ read access to the code),
4. create the hosting (a Static Hosting site, or a Managed VPS that is billed once the beta ends),
5. deploy and publish the site at a public URL.

Each of these is hard to undo, so the person agrees to all of them before the
agent runs `dhq launch`. A good sequence:

- Run `dhq launch --static --dry-run --json` (or `--vps`) and show the person what it would do.
- **Exclude files before launching.** `dhq launch` deploys at once, and every file in
  the repository is uploaded unless it is excluded. Check the files on the branch
  DeployHQ deploys, as the remote repository has it (`git fetch`, then
  `git ls-tree -r --name-only origin/<branch>`); if
  any must not be published (a deploy script, local config), create the project first
  with `dhq projects create`, add them with `dhq excluded-files create -p <permalink> --path <path>`,
  then run `dhq launch --project <permalink>`.
- **Your own domain (Static Hosting):** `dhq launch --custom-domain example.com` (a bare domain gets `www` too by default). The site is live at once on its `deployhq-sites.com` address; the domain only goes live after the person publishes the DNS records `launch` prints. See "Custom domains" below.
- Offer the choice: run `dhq launch`, or go step by step (`dhq projects create`,
  `dhq repos create`, `dhq beta enroll`, `dhq servers create --protocol-type static_hosting`,
  `dhq deploy`), approving each action on its own. See "Set up DeployHQ for this
  project" in [SKILL.md](../SKILL.md).

Some agent permission checks stop commands that bundle several hard-to-undo
actions, and may refuse `dhq launch`. When that happens, the step-by-step
commands are the way forward; the person can also run `dhq launch` in their own
terminal.

## Usage

```bash
# Interactive cold start (prompts as needed)
dhq launch

# Force a target
dhq launch --static
dhq launch --vps

# Agent / CI (structured JSON result on stdout)
dhq launch --static --subdomain my-app --json
dhq launch --vps --accept-cost --region lon1 --size s-1vcpu-1gb --json

# Static Hosting on your own domain
dhq launch --static --subdomain my-app --custom-domain example.com --json

# A site moved from WordPress, whose URLs end in a slash (/about/)
dhq launch --static --subdomain my-blog --trailing-slash force --json

# Inspect intended actions + cost without doing anything (no side effects)
dhq launch --vps --dry-run --json
```

## Flags

| Flag | Description |
|------|-------------|
| `--static` | Force Static Hosting target (skips the target prompt). Refused with `--vps` (exit 1) |
| `--vps` | Force Managed VPS target. Refused with `--static` (exit 1) |
| `--subdomain` | Static Hosting subdomain (default: repo / project name) |
| `--custom-domain` | Static Hosting only, paid plans only: a custom domain for the site (e.g. `www.example.com`). Refused with `--vps` (exit 1). `launch` waits up to a minute for the domain's registration, then reports the DNS records to publish |
| `--no-pair` | With `--custom-domain`: add only that hostname, not the other half of its apex and www pair (added by default; DeployHQ skips it silently for a hostname that is neither an apex nor its www form, and when it is already one of the site's custom domains; on a re-run against a site that has a primary, both new domains redirect to that primary). Refused without `--custom-domain` (exit 1) |
| `--trailing-slash` | Static Hosting only: `strip` (default; `/about/` redirects to `/about`), `force` (`/about` redirects to `/about/`; use for a site moved from WordPress) or `preserve` (both work, no redirect). Refused with `--vps` or an unknown value (exit 1). Shown by `--dry-run`; a re-run applies it to the existing site, and a failure there is only a warning |
| `--region` | Managed VPS region slug (e.g. `lon1`, `nyc3`). List via `dhq api GET /managed_hosting/regions` |
| `--size` | Managed VPS size slug (e.g. `s-1vcpu-1gb`). List via `dhq api GET /managed_hosting/sizes` |
| `--accept-cost` | Acknowledge Managed VPS provisioning — free for early customers during beta, billed monthly afterwards. **Required** for non-interactive VPS provisioning |
| `--branch` | Branch to deploy (default: repo default) |
| `--project` | Existing project permalink to reuse (skips project creation). Without it, see "Which project a launch uses" |
| `--cleanup-on-failure` | Delete the provisioned server if the deploy fails (prevents orphaned managed resources) |
| `--non-interactive` / `--yes` | Never prompt; fail fast with structured errors. Auto-enabled for agents / piped output |
| `--interactive` | Force prompts even in a piped / agent context |
| `--dry-run` | Print intended actions + monthly cost, do nothing |
| `--json` | Structured result on stdout (global flag) |

## Agent / non-interactive contract

- **Config precedence:** flags → env (`DEPLOYHQ_*`) → `.deployhq.toml` → framework detection. A missing required value with no TTY fails fast naming the exact flag — it never hangs.
- **Cost guardrail:** a Managed VPS is a managed resource (free for early customers during beta, billed monthly afterwards); in non-interactive mode it is **never** provisioned without `--accept-cost` (`--yes` alone is not enough). Static Hosting is safe under `--yes`.
- **Which project a launch uses:** `--project`, `DEPLOYHQ_PROJECT` or `.deployhq.toml` when set. Otherwise, without prompting: the account's only project if it has exactly one (whichever repository it is connected to), else the one project connected to this repository, else a new project named after the repository, created and connected by the launch. So an empty account needs no `dhq projects create` first. Two projects connected to this repository, or a project with the repository's name on another repository, stop with `project_ambiguous` and nothing is created.
- **`--dry-run`** emits `{would, requires, warning}` and makes no changes — use it to preview cost and confirm before provisioning a Managed VPS. `would.project` is the existing project it would use; `would.create_project` and `would.project_name` are set when it would create one instead; `requires` lists `a git remote` when there is none. It stops with the same `project_ambiguous` error a real launch would.
- **Success (`--json`)** emits one object: `{status, target, url, project, server, deployment, custom_domain}`, with `custom_domain` present only when one was asked for. In plain mode the final stdout line is the live URL, and the DNS records go to stderr.
- **Idempotent:** re-running reads `.deployhq.toml` and resolves the existing project/server instead of double-provisioning.
- **Eligibility is checked before anything is created:** the `plan_limit_reached` check runs before a project is created or a repository connected. Whether the account has a payment method on file cannot be checked in advance, so that refusal only arrives at provisioning time, as `payment_method_required`.

### Structured error reasons

On failure the error carries a stable `reason`, a `retryable` boolean, a `next_step` an agent can branch on, and an `exit_code` equal to the process exit code:

| Reason | Exit | Meaning / next step |
|--------|------|---------------------|
| `auth_required` | 3 | No credentials in non-interactive mode — set `DEPLOYHQ_*` env vars (signup is interactive-only) |
| `email_verification_required` | 3 | The account's email isn't verified yet — open the verification link that was emailed, then re-run (`retryable: true`) |
| `account_suspended` | 1 | The account is suspended, so every API request is refused. For a trial that has ended or an outstanding payment, a person chooses a plan or settles the payment at `details.url` (the account's plan page); for any other suspension `details.url` is DeployHQ support. An agent cannot resolve this; re-run once the account is active |
| `api_access_restricted` | 3 | The account's plan does not include API access. A person upgrades the plan at `details.url`; logging in again will not help |
| `beta_enroll_required` | 1 | Managed-resources beta not enabled and the user isn't an admin — `details.admin_required=true`; an admin enables it (or use your own server via `dhq init`) |
| `accept_cost_required` | 1 | Managed VPS requested non-interactively without `--accept-cost` — re-run with `--accept-cost` |
| `repo_unreachable` | 1 | No git remote DeployHQ can deploy from, or DeployHQ rejected the repository (for SSH URLs usually a missing deploy key; `next_step` has the key and how to resume). A failure while connecting keeps its own code: 4 for a network failure, 2 for a server error, 3 for 401/403, 5 for 404 |
| `project_ambiguous` | 1 | No project is configured and more than one could be meant; nothing was created. `details.projects` lists the permalinks: ask the person, then re-run with `--project <permalink>` |
| `project_create_failed` | 1 | No project is configured and creating one failed; the message has the API's reason. Fix it and re-run, or create it with `dhq projects create` and pass `--project`. A network or server failure keeps its own code (4 or 2), and 401/403 is 3 |
| `plan_limit_reached` | 1 | Free-plan limit hit (e.g. 1 static site) — upgrade or remove an existing resource |
| `payment_method_required` | 1 | Provisioning was refused because the account has no accepted payment method for the hosting requested (a Managed VPS always needs one). A person must add a card at `details.payment_url` (the account's Payment Details page); an agent cannot do this. If `details.project_created` is `true`, the project named in `details.project` was created by this run and has no server: re-run the same `dhq launch` command with `--project <permalink>` added once the card is in place (the project is also saved to `.deployhq.toml`), or remove it with `dhq projects delete <permalink>`. `launch` never deletes it automatically |
| `subdomain_taken` | 6 | Static Hosting subdomain already in use — choose another `--subdomain` |
| `custom_domain_invalid` | 1 | The API refused the hostname given with `--custom-domain` (not a valid domain, or one DeployHQ cannot use, or already in use). No server was created. Pass a different `--custom-domain`, or launch without it and add the domain later with `dhq domains add`. If `details.project_created` is `true`, this run created the project named in `details.project`, as with `payment_method_required` |
| `rate_limited` | 1 | Per-account provisioning rate limit hit (HTTP 429) — **retryable** (`retryable: true`); back off for `details.retry_after` seconds and re-run the same command. Distinct from `plan_limit_reached` (a hard 422 cap) |
| `provision_failed` | 2 | The server failed to provision — check the named resource; retry. 2 is for a server-side or unknown failure; a network failure keeps its own code (4), and a refused API call keeps its own (1 for a 422, 3 for 401/403, 5 for 404) |
| `deploy_failed` | 2 | Provisioning succeeded but the deploy failed — the managed-resource server is named with its teardown command; `--cleanup-on-failure` removes it automatically. A failure with a known kind (auth, network, not found) keeps its own code |

## Custom domains

A custom domain is requested along with the site. It is reported in the JSON
result under `custom_domain`, whose `status` is one of:

| `custom_domain.status` | Meaning | What to do |
|---|---|---|
| `dns_records_required` | The domain is on the site. `custom_domain.domains[].dns_records` holds the CNAME and TXT records | Hand both records to the person (for an apex domain they use an ALIAS/ANAME or CNAME flattening). It goes live automatically once both are detected |
| `registering` | Still being set up when `launch` stopped waiting (a minute): the TXT record is not issued yet | Get it later with `dhq domains show <domain> -p <project> -s <server> --json` |
| `active` | The domain is live | Nothing |
| `failed` | Registering it failed; `custom_domain.errors` says why | `next_step`: remove it and add it again with `dhq domains` |
| `expired` | A re-run found the domain on the site, but it was not verified in time: publishing DNS records will not bring it back. The site itself is live | `next_step` has the exact commands: remove it, then add it again, and hand the person the new records |
| `not_added` | The domain was refused (no paid plan, too many requests) or the server does not support this: nothing was added | Read `custom_domain.errors`, then follow `custom_domain.next_step`. `custom_domain.retryable` is `true` for a rate limit |

Only a hostname the API refuses (`custom_domain_invalid`, exit 1) fails the launch:
any other problem with the domain leaves `launch` exiting 0 with `status: "live"`,
because the site is up. `url` stays the `deployhq-sites.com` address until the domain
is `active`; report that address to the person until then.

`dhq launch --custom-domain` on a folder that has already launched adds the domain
to the existing site, or reports it if it is already there. `--dry-run` shows the
domain under `would` without calling the API. With a terminal and no flag, `launch`
offers to add a custom domain; it never asks when no one is there to answer.

## Notes

- Static Hosting deploys are git-based (a connected repo + DeployHQ's build pipeline). `launch` connects the repo for you; it does not yet upload a local build directory.
- **SSH repositories (`git@...`): deploy key first.** DeployHQ checks access with the project's deploy key as soon as the repo is connected, so `launch` adds the key before connecting: through the `gh` CLI for GitHub when it is installed and signed in, otherwise by showing the key (and, for GitHub, `https://github.com/<owner>/<repo>/settings/keys/new`) and waiting in interactive mode. A key `gh` finds already on the GitHub repository (say from an earlier run) is not added again, and no key or instructions are shown. If the repository is still rejected, `launch` stops with `repo_unreachable`; `next_step` holds the public key, where to add it, and how to resume (re-run the same `dhq launch` command with `--project <permalink>` added), and nothing is provisioned for a project with no repository.
- **Rollback:** both targets roll back the same way — `dhq rollback <earlier-deployment>` redeploys that completed deployment's revision through the same pipeline (`dhq deployments list` shows history). There's no separate static-vs-VPS rollback command.
- Managed VPS and Static Hosting require the **managed-resources beta**. `launch` enrolls the account automatically when an admin runs it (the enrollment endpoint is idempotent and admin-gated); non-admins get `beta_enroll_required`.
- **Pricing during beta:** Managed VPS and Static Hosting are free for early customers while in beta; the listed monthly rate applies once the beta ends. The CLI's runtime copy is gated by a single switch (`meteredResourcesInBeta` in `internal/commands/metered.go`) — flip it when the resources go GA, and update this beta wording in the same change.

### Checking eligibility & enrolling manually (escape hatch)

`launch` handles enrollment automatically, but an agent can inspect or drive it directly via `dhq api`:

```bash
# Am I eligible? The flags live on the `account` sub-object of the profile
# response: account.beta_features, account.static_hosting_eligible,
# account.managed_vps_eligible.
dhq api GET /profile --json

# Enable the managed-resources beta (admin required for the first enrollment;
# already-enrolled accounts are idempotent).
dhq api POST /beta/enrollments --body '{"protocol":"static_hosting"}'
```
