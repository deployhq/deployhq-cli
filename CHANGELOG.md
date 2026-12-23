# Changelog

All notable changes to the DeployHQ CLI are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).
While the CLI is pre-1.0, minor versions may carry breaking changes to the public
`pkg/sdk` surface; these are always called out under **Breaking (SDK)**.

## [Unreleased]

### Changed

- **`dhq mcp`** and the agent skill no longer call the hosted MCP server
  read-only: it can also deploy and change project settings when the account and
  the user allow it.

## [0.26.0] - 2026-12-03

### Added

- **`dhq domains list | show | add | remove | check`**: custom domains for a
  Static Hosting site, scoped by `-p <project>` and `-s <server>` (name or
  identifier). Static Hosting sites are created inside a project; they can't be
  global servers. `add` prints the two DNS records to create (the CNAME, with an
  ALIAS/ANAME note for an apex domain, and the TXT ownership record); the
  domain goes live automatically once both are detected. `add` also adds the
  other half of the apex and www pair by default, so a bare domain gets `www`
  too; `--no-pair` adds only the hostname you typed. DeployHQ registers a domain in
  the background and the TXT record exists only once that finishes, so `add`
  waits up to a minute for it: `--no-wait` skips the wait and prints what the
  server returned; if the wait runs out, `add` says so, exits 0 and names the
  command that shows the records later; a domain that cannot be set up prints
  the reason and exits non-zero. `check` asks for a pending domain to be
  checked now (at most once a minute). `show` lists any verification errors
  and, while the domain is pending, repeats the records. `remove` takes a
  hostname or identifier and asks for confirmation unless `--yes`, which
  non-interactive mode requires. Custom domains need a paid plan: that refusal
  now explains itself (error code `paid_plan_required`, with the API's hint and
  a link to the plans page).
- **`dhq launch --custom-domain <hostname>` and `--no-pair`**: launch Static
  Hosting on your own domain. Refused with `--vps` (exit 1). A hostname the API
  refuses fails the launch with `custom_domain_invalid` (exit 1) and no server is
  provisioned (a project created by that run stays, and the error names it and
  how to delete it); any other problem with the domain (no paid plan, rate limit,
  failed registration) leaves the launch exiting 0 and `status: "live"`, with the
  problem and a concrete `next_step` under `custom_domain` in `--json`. After the
  deploy, launch waits up to a minute for the domain to register and prints the
  CNAME and TXT records to publish, on stderr so the final stdout line stays the
  live URL. The site keeps its `deployhq-sites.com` URL until the domain is live.
  Re-running launch adds the domain to the existing site, or reports it if it is
  already there.
- **`dhq servers redirects list | add | update | remove | reorder`**: redirect
  rules for a Static Hosting site, scoped like `dhq domains` (`-p` and `-s`;
  `-s` defaults to the configured server). Rules apply within about a minute,
  without a deploy. `add <source> <destination>` takes `--status` (301,
  302, 307 or 308, checked before any request), `--query "p=:id"` to match
  query parameters (e.g. WordPress `?p=` links) and `--position`. `update
  <identifier>` sends only the flags given; `--query ""` removes the matcher
  and `--position` moves the rule. `reorder <identifier>...` sets the order
  rules are checked in and must name every rule exactly once. `remove` asks
  for confirmation unless `--yes`, which non-interactive mode requires. `list`
  also shows the rules and skipped lines of the active deployment's
  `_redirects` file (checked first, so it wins), lists notes on lines applied
  in a normalised form apart from skipped ones, and warns about a rule that a
  file rule overrides for some or all of the URLs it matches, or that an
  earlier rule takes over completely. The account-wide limit of 60 redirect
  changes per hour is a retryable error with the wait time. A change refused
  while the site is publishing a deployment, or a failed publish, is a
  retryable error that changed nothing.
- **`dhq domains primary <hostname>`**: make an active custom domain the one
  visitors land on. A domain that is not active is refused with the reason;
  one that is already primary is left as it is. While a deployment of the site
  is running the change is refused with a retryable error and nothing
  changes. The `dhq domains` help now describes several custom domains per
  site (up to five by default, any hostnames), each non-primary one
  redirecting to the primary.
- **`--trailing-slash strip|force|preserve`** for Static Hosting on `dhq
  servers create`, `dhq servers update` and `dhq launch --static`: how the site
  treats `/about` and `/about/`. `force` keeps the URLs of a site moved from
  WordPress working. Unknown values are refused before any request, as are
  other server types on `dhq servers create` and `--vps` on `dhq launch`.
  `dhq servers update` warns when the server does not
  confirm the mode (a site that never chose one counts as `strip`), explains
  an update that sends only `--trailing-slash` to another server type,
  reports a mode that could not be published (site busy, hourly limit,
  publish failed) as retryable while the rest of the update is saved, and a
  `dhq launch` re-run applies it to the existing site, warning when the saved
  server is not Static Hosting and `--trailing-slash` cannot apply, or when
  the site does not confirm the mode.
- **`dhq domains add`** (and `dhq launch --custom-domain`) help and the skill
  now say the other half of the apex and www pair is also offered on later
  adds, redirecting to the site's primary domain; it is skipped only when it
  is already on the site or the hostname has no pair.
- **SDK**: `RedirectRuleShadow.Line` is a pointer and
  `RedirectRuleShadow.RuleIdentifier` names an earlier rule;
  `RedirectFileWarning.IsNote()`; `ListRedirectRules`, `CreateRedirectRule`, `UpdateRedirectRule`
  (`RedirectRuleUpdateRequest.Position` moves a rule),
  `DeleteRedirectRule` and `ReorderRedirectRules`, scoped with
  `ProjectServerRedirects`;
  `MakeCustomDomainPrimary`; `HostedWebsiteAttributes.TrailingSlash`,
  `ServerUpdateRequest.HostedWebsite` (sent as top-level
  `hosted_website_attributes` by `UpdateServer`) and `StaticHostingInfo.TrailingSlash`.
- **SDK**: `ListCustomDomains`, `CreateCustomDomain`, `DeleteCustomDomain`,
  `RefreshCustomDomain`, scoped with `ProjectServerDomains`; `APIError.Hint` and `APIError.IsPaidPlanRequired()`.
  Error responses with an `error_code` but no `error` field now report the code
  rather than the raw JSON body. `APIError.RetryAfter` also reads a
  `retry_after` in an `{"error": ...}` response body when the header is missing.

### Fixed

- **`dhq launch` works non-interactively with no project configured**, so an
  agent or CI job can launch from an empty account. It used to stop with "No
  project specified". It now reuses the project already connected to this
  repository, or creates one named after the repository as the interactive
  "Create a new project" choice does. With exactly one project in the account
  that project is still used, as before, whatever repository it is connected to.
  Otherwise, two projects connected to the repository, or a project with the
  repository's name on another repository, refuse with `project_ambiguous`
  (exit 1) and nothing is created; a failed create reports
  `project_create_failed`. `--dry-run` creates nothing and reports
  `would.create_project` and `would.project_name`.
- **`dhq launch --static --vps` is refused (exit 1)** before any API call. Static
  Hosting used to win silently and a real deploy followed.
- **A rate-limited `dhq domains` command reports `retry_after`** as a number of
  seconds in its `--json` error, next to `retryable`, instead of only in the
  suggestion text.
- **`dhq domains` uses the configured server when `-s` is absent**: `-s` first,
  then `DEPLOYHQ_SERVER`, then `server` in `.deployhq.toml`, which `dhq launch`
  writes. It used to exit 2 asking for `-s`. With no server at all
  the error now exits 1.
- **`dhq servers update` accepts a server name**, as its examples show. A value
  that is not a server identifier must match a server name exactly (ignoring
  case); it used to fail with "not found". A partial name updates nothing. An identifier is still sent as is,
  with no extra request, and a name shared by two servers is refused without
  updating either. A name may contain any character, `%` and `/` included: the
  Go SDK's `UpdateServer` now escapes the server it is given into one path
  segment. The skill reference documents the name form.

### Changed

- **Installed copies of the skill are reported as outdated** (its version is
  now 3), so they pick up `dhq domains`.
- **`dhq profile update --email`** no longer changes your e-mail address. The
  API now refuses address changes through `PATCH /profile`, which skipped the
  current-password check and verification of the new address. The flag is
  hidden and fails before any request with a hint to change it on your DeployHQ
  Identity profile (`https://identity.deployhq.com/email_addresses`).

### Breaking (SDK)

- `ProfileUpdateRequest.EmailAddress` is removed, for the same reason. Code that
  set it now fails to compile instead of receiving a `422` at runtime.

## [0.25.0] - 2026-11-06

### Added

- **`dhq skills show [reference]`** prints DeployHQ's skill for AI agents (or
  one of its references) without installing anything. An agent can read it in
  the session it is working in: a skill installed with `dhq skills install` is
  only loaded by the agent's next session. Plain Markdown, also when piped;
  `--json` gives `{name, content, references}`.

### Fixed

- **Getting AI agents to the skill**: agents act on the CLI's errors but rarely
  run `dhq --help`, and a skill they install mid-session isn't loaded until
  their next one. The first messages of a new setup (the "not signed in"
  guidance, `next_step` in `dhq auth status --json`, `dhq doctor`, and the
  "No project specified" errors, including `dhq deploy`'s for an account with
  no projects yet) now ask the agent
  to read the setup steps with `dhq skills show` before going on. In `--json`
  output their recovery actions add `read_setup_skill` (`dhq skills show`).
  `dhq --help` says the same. Installing for future sessions is offered for the
  running agent only (for example `dhq skills install --agent claude-code`),
  not for every AI tool on the machine.
- **The skill says to exclude files before the first deploy.** Every file in
  the repository is uploaded unless excluded; the setup steps now say to check
  the files on the branch DeployHQ deploys (the remote's, not the local
  checkout) and exclude deploy scripts or local config first, and, since
  `dhq launch` deploys straight away, to create the project, add the
  exclusions, then run `dhq launch --project <permalink>`. `dhq deploy`'s hint
  for an account with no projects, which suggests `dhq launch`, says the same.
- **The skill says DeployHQ hosting is free during the beta** and may be billed
  once it ends. It said "billed once the beta ends", which agents passed on as
  "may be a paid resource".
- **Installed copies of the skill are now reported as outdated**, so
  `dhq skills list` shows them and `dhq hello` refreshes the running agent's
  copy (the skill's version is now 2; it hadn't changed since the skill was
  added, so older installs were never flagged). `dhq skills install` always
  rewrites it.
- **`dhq deployments logs`** prints each log entry's detail under its message,
  as the DeployHQ web app does (command output, the list of excluded files, an
  error's cause). Without it, "Excluded files for server ..." showed no files.
  Without `--step`, `--json` now returns every step's logs as JSON (an empty
  array before a deployment has steps, and an `error` for a step whose logs
  couldn't be read); without `--json` it prints text as before, also when piped.
- **Signing in or signing up "in a separate terminal window"** now says
  "not with the agent's `!` shortcut, which gives dhq no terminal to prompt in"
  as well. Agents read "not through the AI agent" as allowing it, and suggested
  `! dhq auth login` / `! dhq signup`, which always refuse there. The hint for
  adding a password-only server with `--password-stdin` says the same.
- **`dhq repos create` / `dhq repos update` with an HTTPS git URL**: DeployHQ
  saves the branch of such a repository without checking it, so a branch that
  isn't in the repository was accepted and the first deployment failed. dhq now
  checks the branch against the repository's branch list and fails (exit code 1)
  with the branches and the command to pick one. When the list can't be read,
  it carries on as before. Branch names in these messages are now quoted when
  they contain shell syntax, as they may be pasted into a command.
- **`dhq repos create` with an HTTPS URL** no longer suggests adding the
  project's deploy key: such a repository is read with a username and password
  (or nothing, when public), never with the key.

## [0.24.0] - 2026-11-04

### Fixed

- **Not signed in**: the sign-in guidance (error hints, `dhq auth status`,
  `dhq doctor`) now also says that a person with no DeployHQ account runs
  `dhq signup` themselves, in a separate terminal window. In `--json` output
  the recovery actions add `ask_user_to_signup_in_separate_terminal`
  (`dhq signup`) after the login action.
- **`dhq signup`** now switches the CLI to the new account, as `dhq auth login`
  does. Before, an account already named in the global config kept being used
  for every command after signing up. When the `DEPLOYHQ_ACCOUNT` environment
  variable or a `.deployhq.toml` in the folder (or a parent folder) still names
  another account, which takes precedence over the global config, it now warns
  that dhq keeps using that account, names where it comes from and says how to
  change it (in `--json` output, at the start of
  `next_step`).
- **`dhq repos create` / `dhq repos update`**: when `--branch` names a branch
  that isn't in the repository, DeployHQ saves another branch instead. The
  command now fails (exit 1) naming the branch that was saved, lists the
  repository's branches (up to 20) and says how to pick one. In `--json` output
  the error carries `set_branch` and `list_branches` recovery actions. A
  repository with no branches yet (no commits) gets "push a commit, then set
  the branch" instead.
- **`dhq repos update`** on a project with no repository yet now says so and
  points at `dhq repos create` (exit 1), instead of failing with
  "500 Internal Server Error".
- **`dhq servers create`** with `--protocol-type static_hosting` or
  `managed_vps` on an account that isn't enrolled in the beta now explains
  that the account has to be enrolled first, with `dhq beta enroll --protocol
  <type>` (needs an account admin). In `--json` output the error carries an
  `enroll_in_beta` recovery action.
- **`dhq auth login`** asks for the account again when the answer is empty,
  instead of going on to ask for the email and API key. After three empty
  answers it fails with "Account is required".
- **`dhq signup`**: when the email address isn't verified yet, the suggested
  next steps are now for after verification ("Once you've verified your
  email:"), since the API refuses requests until then. In `--json` output,
  `check_status` is followed by `create_project_once_email_verified` instead of
  a project listing. `dhq hello` uses the same wording.
- **`dhq signup`** in non-interactive mode now leads with "Signing up needs the
  person at the keyboard: dhq can't ask for a password in non-interactive
  mode", instead of "--password is required in non-interactive mode".
- **Help text**: `dhq templates commands create/update --timing` now lists the
  values DeployHQ accepts (`all`, `first` or `after_first`) instead of
  "before/after", and `dhq deployment-checks --fail-on-unfixed-only` now says
  it fails only on findings that have a fix available, not on those without
  one.

### Changed

- **`dhq --help`** now tells AI agents to install DeployHQ's skill with
  `dhq skills install` and follow it, or read
  `https://www.deployhq.com/agents.md`.
- **Skill**: says that a Managed VPS needs a payment method on the account and
  Static Hosting does not (an account that isn't paying yet can have one site).

## [0.23.0] - 2026-10-30

### Changed

- **`dhq mcp`** now points at the hosted DeployHQ MCP server
  (`https://mcp.deployhq.com/mcp`): in a terminal it prints the setup (the
  `claude mcp add --transport http` command and an `mcpServers` JSON snippet;
  `--json` returns the same, even when stdin is piped). The hosted server is read-only for now. The local
  `deployhq-mcp-server` stdio launcher moved behind `dhq mcp --local`. When stdin
  is piped, as with existing `{"command": "dhq", "args": ["mcp"]}` client
  configs, it still starts the local server and warns that this is deprecated.
  `MCPConfigSnippet()` now returns the hosted `http` config. Setup guidance goes
  to stderr and only the JSON config snippet to stdout. `dhq commands --json` now
  reports `dhq mcp` as JSON-capable (still not safe for automation, since bare
  `dhq mcp` with piped stdin starts the local server).

## [0.22.0] - 2026-10-28

### Added

- **`dhq server-groups create` / `dhq server-groups update`**: `--transfer-order`
  (`sequential` or `parallel`) sets how a deployment to the group moves through
  its servers — each server's whole deployment as one unit, or each step
  finished on every server before any server starts the next. Sent as `transfer_order`
  only when given; omitted, nothing is sent, so the backend's default applies on
  create and the group's current order is kept on update. Any other value is
  rejected locally, before any request. A backend that does not yet default
  the field (deployhq/deployhq#1256) refuses a create without it with `422
  transfer_order is not included in the list`; pass the flag there.

- **SDK**: `ServerGroupCreateRequest.TransferOrder` and
  `ServerGroupUpdateRequest.TransferOrder` (`transfer_order`, `omitempty`).
  Purely additive.

- **`dhq projects apply-suggestions [path]`**: adds DeployHQ's suggested build
  settings (build commands, excluded files, build cache files) to any project,
  not only DeployHQ hosting set up by `dhq launch`. Shows what it will add,
  `--dry-run` previews, and re-runs only add what is missing. Build commands are
  added only when the project has none, and stop at the first that fails, with
  the commands to add the rest manually. Exits non-zero if any item could not
  be added.
- **SDK**: `APIError` now carries the structured fields some error responses
  include (`ErrorCode`, `Detail`, `UpgradeURL`, `SuspensionType`,
  `SuspensionReason`) and the `AccountURL` the request was sent to, with
  `IsAPIAccessRestricted`, `IsAccountSuspended`, `IsPaymentSuspension` and
  `IsPaymentMethodRequired` helpers. `Message` keeps its existing meaning.

- **`--server`** on `excluded-files`, `config-files`, `ssh-commands` and
  `integrations` `create` and `update`: target specific servers or server
  groups by name or identifier (repeatable or comma-separated). An unknown or
  ambiguous name fails with the available choices instead of guessing, and so
  does an identifier that matches no server or group in the project, rather
  than saving a resource that targets no server. If listing the project's
  servers or groups fails, an identifier is confirmed with the project before
  it is used.
- **`--all-servers`** on the same `update` commands. Without either flag, an
  update leaves the existing targeting unchanged.
- **`dhq config-files create --build-only`**: a file that is only available
  to build commands and never uploaded to a server — previously the
  accidental result of every create, now an explicit choice.

### Changed

- **`dhq commands --json`**: the commands that start a deployment right away
  (`deploy`, `rollback`, `retry`, `deployments create`, `deployments retry`,
  `deployments rollback`) and `signup` now carry `requires_confirmation: true`
  (the former change what runs on your servers, the latter creates an
  account). `safe_for_automation` now means deterministic in non-interactive
  mode and fine to run without a person watching, so `auth token` is no
  longer marked safe, because it prints the API key.

- **`dhq templates server-groups create` / `update`**: `--transfer-order` help
  now names the two accepted values, matching the project-level command.
  Behaviour is unchanged.

- **`dhq server-groups` help** no longer claims a deployment reaches every
  server in a group in parallel; it describes the group's transfer order
  instead.

- **`dhq projects create`**: checks for a project with the same name first. In
  non-interactive mode it lists the existing project and fails unless
  `--allow-duplicate` is passed; interactively it asks. The new project is saved
  to `.deployhq.toml` in the current directory (never replacing a different
  project already there, a file it can't read, or creating one that would hide
  a parent folder's `.deployhq.toml`), so later runs in the folder reuse it;
  `--no-save` opts out. The account it was created in is saved with it, so a
  project created with `--account` isn't later looked up in the global config's
  account; a file that names a different account is not linked, and a warning
  gives the commands to link it. The folder is only linked inside a git
  repository; elsewhere (for example the home folder) nothing is written and
  the `dhq config set project` command to link it is printed instead.
- **`dhq launch`**: saves a newly created project to `.deployhq.toml` right
  away, so a re-run after a later failure reuses it instead of creating
  another, and asks before creating a project whose name already exists. As
  with `dhq projects create`, the account is saved with the project, and a
  folder whose file names a different account is not linked, and nothing is
  written outside a git repository.
- **`dhq init`**: if a project with the entered name already exists, the
  wizard lists it and creates another only when the same name is submitted
  again.
- **Agent skill guide**: first-time setup is now a series of small steps the
  person approves one at a time. The guide asks whether the person already has a
  DeployHQ account, has them sign in or sign up in their own terminal, asks where
  to deploy (their own server or DeployHQ hosting) and waits for the answer, asks
  before changing anything on their server, and asks before the first deploy,
  reporting success only once the deployment status is `completed`. `dhq launch`
  is described as an option for DeployHQ hosting rather than the default path,
  with the actions it bundles listed up front. The guide no longer suggests
  putting API keys or passwords on a command line run by an agent.
- **`dhq signup`**: `--accept-terms`. Sign-up now asks the person to accept the
  Terms of Service (https://www.deployhq.com/terms) instead of accepting them
  silently; an empty answer is a no. In non-interactive mode `--accept-terms` is
  required, so terms are never accepted without someone saying so. `dhq hello`
  and `dhq launch` sign-up use the same prompt.

- **Root help**: `dhq --help` points AI agents to the setup instructions at
  https://www.deployhq.com/agents.md.

- **Sign-in guidance**: when `dhq auth login` (or any command that needs
  credentials) can't prompt, e.g. under an AI agent, it now tells the person to
  run `dhq auth login` themselves in a separate terminal window, or to set the
  `DEPLOYHQ_*` environment variables for CI, instead of suggesting the API key be
  passed as a flag. It never suggests pasting a key into an AI chat. The three
  "X is required in non-interactive mode" errors of `dhq auth login` are now one
  auth error (exit code 3). The JSON `recovery` action for auth errors is renamed
  from `login` to `ask_user_to_login_in_separate_terminal`.

- **API key location**: help and hints now point to Settings → Security → API
  Credentials (`https://<account>.deployhq.com/security`), where the key
  actually is, instead of "Profile → API Key".

- **`dhq auth status`** checks the credentials with DeployHQ instead of only
  reporting that some are stored, and resolves them exactly as API commands do
  (flags, `DEPLOYHQ_*` environment variables and config files win; the stored
  login for the same account fills gaps), so it reports the account those
  commands use. Previously, with credentials in the environment, it could
  check and report a different, stored account. `status` is now
  `authenticated`, `email_verification_required`, `invalid_credentials` (wrong
  or revoked key, or no such account), `api_access_restricted` (plan without
  API access), `unconfirmed` (network or server error) or `not_logged_in` (no
  credentials found; `--json` used to write nothing). `--json` adds
  `source`/`sources` (`env`, `flag`, `file`, `stored`, or `mixed`) and
  `message`/`next_step`; text output has a `Source:` line. For credentials
  from a config file, the hint names `dhq config show`. Like other commands, it
  answers in JSON when stdout is piped. `not_logged_in` names the configured
  account, if any, and where that setting came from.

- **Account given as a hostname** (e.g. `DEPLOYHQ_ACCOUNT=acme.deployhq.com`) is
  now normalised to the subdomain when credentials are resolved, so it also
  matches a stored login for that account.

- **Unverified email**: an API request refused because the account's email
  address isn't verified yet now fails with "Your DeployHQ email address isn't
  verified yet..." and a hint to open the verification link (exit code 3,
  `retryable: true`, recovery `dhq auth status`), instead of a raw
  `403 email_verification_required`. `dhq auth login` and `dhq hello` save valid
  credentials and say the email still needs verifying.

- **Sign-up output**: `dhq signup` and `dhq hello` say "check your inbox" when
  the new account's email still needs verifying, and warn when the requested
  account name wasn't available as-is (e.g. `acme` became `acme6`). `dhq signup
  --json` adds `requested_account_name`, `account_name_changed` and `next_step`,
  and no longer prints the API key: it is saved with the credentials, and
  `dhq auth token` prints it. `credentials_saved` says whether that worked;
  when it is `false`, `next_step` asks for a sign-in with `dhq auth login`.
  Non-interactive sign-up errors no longer suggest putting a password in the
  command.
- **`dhq servers create`**: `--password-stdin` reads the server password from
  stdin, or asks for it with hidden input in a terminal, so it never has to be
  typed into the command. When a password is required (FTP/FTPS, or SSH without
  `--use-ssh-keys`) and none is given, an interactive terminal now prompts for
  it with hidden input; non-interactive runs fail before any request, with a
  hint to add password-based servers from your own terminal or the DeployHQ
  web app rather than handing the password to an AI agent.

- **`dhq servers create`** help leads with the key-based SSH example; the
  password example moves to the end, uses `--password-stdin`, and warns that a
  password typed into a command ends up in shell history.

- **`dhq build-configs create` / `update`**: `--server` (name or identifier,
  repeatable or comma-separated) chooses which servers a build configuration
  override applies to. Previously there was no way to target an override from
  the CLI, and an override with no servers never applies to a deployment.
  `create --server` creates the override and then targets it; `create` without
  `--server` now warns that the override will not apply and prints the
  `update --server` command to fix it. `update --server` replaces the
  override's servers. Only the project's own servers are accepted: an unknown
  identifier, a server group (an override never applies through one) or a
  name shared by several servers fails before anything is sent.

- **`dhq build-configs create` / `update`**: `--packages` is now rejected with a
  hint to use `dhq build-languages set --build-config`. DeployHQ never applied
  language versions sent this way, so the flag silently did nothing. The
  `dhq language-versions list` tip now points at `dhq build-languages set`
  instead of `--packages`.
  `update` with no flags now fails locally instead of sending an empty request.

- **`dhq excluded-files update`**: `--path` is now optional, so a rule can be
  re-targeted without restating its pattern.
- **`dhq excluded-files list --json`** / **`show`** now include an empty
  `servers` list instead of omitting it, so a rule that applies to no server
  is visible.

- **`dhq config show --json`** now masks the API key (e.g. `sekr****1234`), as
  the table output already did, with and without `--resolved`. Scripts that read
  the key from this output must switch to `dhq auth token`, which prints the
  stored login's key (a key given through `DEPLOYHQ_API_KEY` or a config file
  is already in the script's hands).

### Fixed

- **SDK / `dhq repos create`, `dhq servers create`, `dhq launch`**: connecting
  a repository (`CreateRepository`, `UpdateRepository`) and creating a server
  (`CreateServer`) now wait up to 60s instead of 30s, since DeployHQ checks the
  connection before answering. Every other request keeps the 30s default, a
  shorter deadline on the caller's context still applies, and a client passed
  with `WithHTTPClient` keeps its own timeout. Purely additive.

- **`dhq launch --json`**: a suspended account or a plan without API access now
  fails with `reason: account_suspended` or `reason: api_access_restricted`,
  a `next_step`, and the page that resolves it in `details.url`, like every
  other launch failure, instead of the generic error shape. Exit codes are
  unchanged (1 and 3). `--dry-run` reports them the same way.

- **`dhq config init`**: now writes the `--project`, `--account` and `--email`
  values it is given instead of an empty project entry. `--api-key` is never
  written to a config file.
- **`dhq launch` / `dhq init`**: connecting a private GitHub repository over SSH no
  longer fails on a first run. DeployHQ checks access with the project's deploy key
  as soon as the repository is connected, so the key is now added to the
  repository first (via the `gh` CLI when available) and the repository connected
  after. If the key can't be added automatically, the commands show the public key
  and the GitHub page to paste it into (`/settings/keys/new`), and connect once it
  is there.
- **`dhq launch`**: a repository that can't be connected now stops launch with a
  `repo_unreachable` error that includes the public deploy key, where to add it,
  and how to resume (the same command with `--project <permalink>`), instead of warning
  and carrying on to provisioning with a project that has no repository.
- **`dhq launch` / `dhq init`**: re-running after the deploy key was already added
  to GitHub (for example when only the repository request failed) no longer asks
  you to add the key again. `launch` checks the repository's deploy keys with
  `gh` first and skips adding a key that is already there, and both commands
  treat gh's "key is already in use" as the key being in place.
- **`dhq repos create`**: a rejected SSH repository's error now includes the
  project's public deploy key, where to add it, and the command to re-run.
- **`dhq launch --json`**: a failed launch now writes exactly one JSON object to
  stdout (the structured error with `reason` / `next_step`, plus the
  `exit_code` and `recovery` fields the generic error object carried).
  Previously a second, generic error object followed it.
- **`dhq launch`**: a refusal now exits with the documented code for its kind —
  1 for something the person must change (`plan_limit_reached`,
  `accept_cost_required`, `beta_enroll_required`, `repo_unreachable`,
  `rate_limited`), 3 for auth (`email_verification_required`), 6 when the
  subdomain is taken — instead of 2 (internal error). The same code appears as
  `exit_code` in `--json`. Command-argument and flag errors (wrong number of
  arguments, unknown flag, flag without a value) now exit 1 instead of 2.
- **Agent skill guide**: the configuration reference documented
  `dhq configure init|show|set|unset`, which run the interactive wizard and refuse
  inside an agent; it now documents the working `dhq config` subcommands. It also
  notes that `dhq hello`, `dhq init` and `dhq configure` refuse to run in
  non-interactive mode.
- **Suspended accounts in `dhq auth status` and `dhq launch --dry-run`**: when
  the account is suspended (trial ended, payment outstanding, or suspended by
  DeployHQ), `auth status` now reports `status: "account_suspended"` with the
  cause and the page that resolves it, instead of `unconfirmed` and "re-run".
  `launch --dry-run` now fails the way the real launch does for a suspended
  account or a plan without API access, instead of reporting a successful
  preview.

- **`dhq launch --dry-run`** no longer reports a successful preview for an
  account whose email isn't verified; it fails with the
  `email_verification_required` reason, like the real run.

- **`dhq hello`** sign-up sent no terms acceptance, which the sign-up API
  rejects.
- **`dhq servers create --install-key`** now installs the project's own public
  key (the default) as well as a `--global-key-pair-id` key. Previously it only
  worked with a global key and otherwise silently did nothing. It now tries
  once, says why when it cannot install, and is rejected up front without SSH
  key authentication, without `--hostname`/`--username`, or with either one
  starting with `-` (which `ssh` would read as an option). In non-interactive
  mode it runs ssh with `BatchMode=yes`, so it fails fast instead of waiting
  on a password prompt nobody can answer. Its `ssh-copy-id` step now passes
  `-f`, without which `ssh-copy-id` refused to install a public key that has
  no private key beside it.
- **`dhq servers create`**: when DeployHQ cannot log in to an SSH/rsync server
  because its key is not there yet, the error hint now shows the public key and
  a one-line command to install it, for the project's key as well as a global
  key. The command ends `ssh`'s options with `--`, so the destination is never
  read as one.

- **Plan and billing refusals are explained**: when the account's plan has no
  API access, its trial has ended, it is suspended, or it has no payment method
  for the hosting requested, every command now says which of these it is and links to the
  page that resolves it (plans, payment details, or support), instead of a
  technical error such as `403 api_access_restricted` or a raw JSON body. In
  `--json` output the error carries a distinct `code` (`api_access_restricted`,
  `account_suspended`, `payment_method_required`), `doc_url`, and a `recovery`
  step with a `url`; a plan restriction no longer suggests `dhq auth login`.
  Exit codes are unchanged for commands other than `dhq launch` (see its entry
  above). Recovery breadcrumbs gain an optional `url` field, and `cmd` is
  omitted when a step happens in the browser.
- **`dhq launch`**: the plan-eligibility check now runs before a project is
  created or a repository connected, so an ineligible account is stopped before
  anything is left behind. A provisioning refusal for a missing payment method
  now fails with reason `payment_method_required`, a link to the account's
  Payment Details page, and a prompt to re-run the same command; when this run
  created the project, it also names the project, says to re-run with
  `--project` added, and how to delete it. The project is saved to
  `.deployhq.toml` so a re-run reuses it rather than creating a duplicate.

- **Server targeting on create**: excluded files, config files, SSH commands
  and integrations created with dhq were stored with no target servers, so
  they silently did nothing — an "excluded" file was still uploaded, a config
  file never reached a server, an SSH command never ran, an integration never
  fired. `dhq excluded-files create`, `dhq config-files create`,
  `dhq ssh-commands create`, `dhq integrations create`, the matching
  `dhq templates ... create` commands and the suggested exclusions added by
  `dhq launch` now apply to all servers by default (including servers added
  later). Items created by earlier versions are not changed; re-target them
  with `update <id> --all-servers`.
- **`dhq deploy --wait`** now waits in every output mode. Previously, whenever
  output was JSON (pipes, CI jobs, AI agents, or `--json`), it returned the
  queued deployment and exited 0 before the deployment had run. It now polls
  until the deployment finishes, prints plain progress lines to stderr, and
  writes the **final** deployment to stdout, so `data.status` is `completed`
  and the summary reads `Deployment <id> completed`. A failed deployment, or
  reaching `--timeout`, exits non-zero with the final (or last known) status in
  the error message.
- **`dhq deployments watch`** outside a terminal exits non-zero for any final
  status other than `completed` (previously a `cancelled` status exited 0).
- **Following a deployment survives a failed status check**: `deploy --wait`,
  `deployments watch`, `launch` and `init` retry a check that failed with a
  network error, a server error (5xx) or rate limiting (429), up to three
  times with backoff, instead of stopping at the first one. If it still fails,
  they exit non-zero with "Could not check deployment ... The deployment may
  still be running." and the command to check it. Other refusals (wrong key,
  suspended account, deleted deployment) are not retried. In the live terminal
  view a failed check was reported as `finished with status "running"`, or
  ended silently with exit 0 under `deployments watch`; it is now this error.
- Agent skill: deploy with `--wait` and confirm the final status is
  `completed` before reporting success.
- **`dhq excluded-files create --json`** printed nothing on stdout; it now
  writes the created rule, including its `servers`.
- **Account links**: beta enrolment, plan and billing hints linked to
  `app.deployhq.com`, which does not serve those pages. They now point at the
  account's own pages (`https://<account>.deployhq.com/beta_features`,
  `/account/packages` and `/account/payment_details`), on the configured host
  when `--host` or `DEPLOYHQ_HOST` is set.
- **Agent skill guide**: `dhq build-commands create` examples used a `--name`
  flag that does not exist (the flag is `--description`); the setup steps now
  run the first deploy with `--wait --json` and confirm a `completed` status;
  the `servers create` example uses SSH keys and notes that DeployHQ's key must
  be on the server.

## [0.21.0] - 2026-08-06

### Added

- **`dhq servers create`**: `--key-pair-identifier` provisions a Managed VPS with
  an existing account SSH key, selected by the public identifier that
  `dhq ssh-keys list` prints. Sent as a top-level provisioning param alongside
  `--region`/`--size`/`--os-image`. Omit it to keep the current behaviour, where
  DeployHQ creates and reuses one shared managed key. Rejected locally, before
  any request, for a non-`managed_vps` protocol or alongside
  `--global-key-pair-id` (the ssh/rsync equivalent). Requires the matching API
  change (DHQ-692).

- **SDK**: `ServerCreateRequest.KeyPairIdentifier` (hoisted, `json:"-"`), and
  `ManagedVPSInfo.SSHKey` (`*ManagedVPSSSHKey` — identifier, title, fingerprint)
  for the read-back. Purely additive.

- **`dhq servers create` / `dhq servers update`**: five deployment-configuration
  flags — `--branch` (the server's preferred branch), `--auto-deploy`
  (DeployHQ's native repository auto-deployment), `--atomic` (zero-downtime
  deployments), `--atomic-strategy` (`copy_release` — the default — or
  `copy_cache`) and `--atomic-retention` (past releases to keep; must be `>= 1`,
  rejected locally otherwise, backend default `3`). Both commands accept the
  same set; on `update`, only flags that are explicitly passed are sent, so an
  update never disturbs a setting the operator did not name. `--atomic` must be
  configured **before** the server's first deployment — the backend refuses to
  change it once a deployment exists — and is supported only on `ssh`, `rsync`,
  `digitalocean`, `hetzner_cloud` and `managed_vps` servers. On accounts without
  atomic deployments enabled the atomic fields are stripped server-side and the
  request still succeeds, so verify with
  `dhq servers show <id> -p <project> --json atomic,atomic_strategy,atomic_retention`
  rather than trusting the exit code (DHQ-691).

- **`dhq servers create` / `dhq servers update`**: `--branch ""` now unpins a
  server so it falls back to the repository default. Previously the empty value
  was dropped by `omitempty`, and the command reported success having changed
  nothing. The backend accepts and persists a blank branch (it echoes it back as
  `""`, not `null`).

- **`dhq servers create` / `dhq servers update`**: warn on stderr when `--atomic`
  was requested but the server comes back with atomic off. On accounts without
  atomic deployments enabled the backend strips the atomic params before
  validation and returns 2xx, so this was previously a silent success. The
  create/update response is the read-back the docs asked operators to perform,
  so no extra request is made. stdout stays pure data.

- **`dhq servers create` / `dhq servers update`**: warn on stderr when
  `--branch` is set on a server that belongs to a server group. The backend
  resolves the branch as `server_group.branch || server.branch ||
  repository.branch`, and grouped servers are excluded from auto-deployment
  entirely, so a branch stored on a grouped server never deploys — previously a
  silent no-op. stdout stays pure data.

- **SDK**: `ServerCreateRequest` and `ServerUpdateRequest` gained matching
  `Branch`, `AutoDeploy`, `Atomic`, `AtomicStrategy` and `AtomicRetention`
  fields. Purely additive — no existing field changed, so this is not a breaking
  change for importers of `github.com/deployhq/deployhq-cli/pkg/sdk`. `Branch`
  is a `*string` so an explicitly-cleared branch survives serialisation.

### Fixed

- **Agent skill**: corrected commands and semantics that did not match the CLI.
  `dhq deploy --wait` was documented as blocking, but output auto-switches to
  JSON whenever stdout is not a TTY and the JSON path returns as soon as the
  deployment is queued — so in any pipe, CI job or agent it exits 0 immediately
  without waiting. The skill now documents the create → `deployments watch` →
  `deployments show` composition and requires asserting `status == "completed"`.
  Also: a cancelled deployment exits 0 (only `failed` is non-zero), so the
  blanket "non-zero = failure" claim is now qualified; `ssh-commands create`
  cannot set callback phase, server targeting, timeout or halt-on-error, so a
  `post_deploy` SSH deployment check is documented as the first-class
  alternative; and `--json=<fields>` unwraps the response envelope, so selected
  fields are read as `.<field>` rather than `.data.<field>`. Reference-file and
  eval-suite counts in `CLAUDE.md` corrected (DHQ-695).

- **Agent skill**: `references/global-resources.md` documented
  `dhq ssh-keys create --name --public-key`; neither flag exists. Keys are
  generated server-side and the flags are `--title` (required) and `--type`
  (`ED25519` default, or `RSA`). Also documents `ssh-keys download -o` and
  `ssh-keys delete`.

## [0.20.1] - 2026-07-24

### Fixed

- **`dhq deploy` / `dhq api`**: prompt with an interactive project picker when
  `-p/--project` is omitted, and detect shell-mangled API paths so `dhq api`
  calls with rewritten slashes still resolve (#35).

### Documentation

- **Agent skill discovery**: removed three stale, frontmatter-less `SKILL.md`
  copies (`.claude/`, `.codex/`, `docs/`) that caused `npx skills add` to emit
  "missing required frontmatter" warnings on every install. The canonical skill
  remains `skills/deployhq/SKILL.md`. Added a skills.sh install badge and section
  to the README, and documented the managed-resources eligibility check
  (`dhq api GET /profile`) and beta-enrollment escape hatch in the launch
  reference (#37).

## [0.20.0] - 2026-07-14

Broad expansion of API coverage (DHQ-639): account-level resources, template
sub-resources, managed hosting, and project/server actions. See #31, #32, #33.

### Breaking (SDK)

These affect external importers of `github.com/deployhq/deployhq-cli/pkg/sdk` and
scripts that parse the JSON output of existing commands. They correct types that
never matched the live API (the old fields were populated from a response shape
the backend does not return), so end-user behaviour of `dhq launch` is fixed
rather than regressed.

- **`ManagedHostingSize`**: renamed `Description` → `Label` and
  `PriceMonthly` → `MonthlyCost`; removed `PriceHourly`, `Memory`, `VCPUs`,
  `Disk`; added `Currency`. Matches the `{ "sizes": [...] }` envelope from
  `GET /managed_hosting/sizes`.
- **`ManagedHostingRegion`**: removed `Available`; added `Flag` and `Country`.
  Regions are now served grouped (`{ "grouped_regions": {...} }`).
- **`Client.UpdateConfigFile`**: now takes `ConfigFileUpdateRequest` (all-pointer
  fields for partial updates) instead of `ConfigFileCreateRequest`.
- **`dhq launch --dry-run --json`**: `monthly_cost` is now currency-aware
  (e.g. `£12.00`, `12.00 SEK`) instead of always `$X.XX`. Update any parser that
  assumes a leading `$`.

### Added

- **Account resources**: `dhq folders`, `dhq users`, `dhq account`,
  `dhq profile`, `dhq api-keys`, `dhq teams` (account-level permission groups),
  and `dhq ssh-keys download` (writes with secure `0600` permissions).
- **Project actions**: `dhq projects regenerate-key`,
  `dhq projects undeployed-changes`, `dhq projects ai-overview`.
- **Server actions**: `dhq servers from-global`, `dhq servers metrics` (beta).
- **Global links**: `dhq config-files link-global|unlink-global` and
  `dhq ssh-commands link-global|unlink-global`.
- **Managed hosting**: `dhq hosted-resources list|show|sync|retry-provision` and
  `dhq managed-hosting regions|sizes`.
- **Template sub-resources**: `dhq templates {config-files, excluded-files,
  integrations, commands, build-commands, build-cache-files, build-known-hosts,
  build-languages, build-configuration, servers, server-groups}`.
- **Utilities**: `dhq ip-ranges`, `dhq plans`, `dhq invoices list|download`,
  `dhq detect`, `dhq beta enroll`.
- **SDK**: `NewPublic(account, …)` client path for public, no-auth endpoints
  (`ip-ranges`, `plans`).

### Changed

- `dhq config-files update` now performs partial updates — unset `--path`/`--body`
  flags are no longer sent, so they are left untouched server-side instead of
  being cleared.

[Unreleased]: https://github.com/deployhq/deployhq-cli/compare/v0.26.0...HEAD
[0.26.0]: https://github.com/deployhq/deployhq-cli/releases/tag/v0.26.0
[0.25.0]: https://github.com/deployhq/deployhq-cli/releases/tag/v0.25.0
[0.24.0]: https://github.com/deployhq/deployhq-cli/releases/tag/v0.24.0
[0.23.0]: https://github.com/deployhq/deployhq-cli/releases/tag/v0.23.0
[0.22.0]: https://github.com/deployhq/deployhq-cli/releases/tag/v0.22.0
[0.21.0]: https://github.com/deployhq/deployhq-cli/releases/tag/v0.21.0
[0.20.1]: https://github.com/deployhq/deployhq-cli/releases/tag/v0.20.1
[0.20.0]: https://github.com/deployhq/deployhq-cli/releases/tag/v0.20.0
