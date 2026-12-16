# QueerQueerGo

QueerQueerGo is an open-source catalog for discovering queer creators by topic, content language, and platform. Finding their work often means searching across different feeds, languages, and platforms. We're building a single place to explore it and help creators who are still building an audience get discovered, even when social media feeds rarely surface their work.

**License:** GNU AGPL-3.0-or-later with a Section 7(b) attribution term for applicable material. See [License and attribution](#license-and-attribution).

## Participation and privacy

All public content on QueerQueerGo can be read without an account. We ask for the data needed for each action. The data inventory explains who can see it, which records expire automatically, and which retention periods are still open. If ReloQueer adds restricted information about local organizations, it may require user verification to protect those organizations. See the [data inventory](docs/data-inventory.md) for the current implementation and outstanding retention decisions.

Joining the catalog is voluntary. Signed-in members can suggest a creator, and the editorial team can prepare a private draft or send an invitation. A public profile appears only after the creator reviews the exact version and explicitly agrees to publish it and an editor approves it. Creators choose the name, description, photo, and public links that represent them. They can update their information and withdraw their consent to appear in the catalog.

Private contact details and account-verification materials stay out of public profiles. We use those details for outreach and those materials for verification. A creator's public presence on another platform does not grant permission to list them in this catalog.

## Getting started

On Windows, [start the local review environment](docs/review-local.md) to try the full publication workflow with fictional data and a test founder account. Start Docker Desktop, then run from the repository root:

```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File .\scripts\start-review.ps1
```

Open http://localhost:5174. The script applies migrations and starts the web app, Go API, and local sign-in fixture. For a manual catalog setup, follow the steps below.

The SvelteKit catalog reads from a Go API backed by PostgreSQL.

You need Go 1.26+, Node.js 22.17+, and PostgreSQL 17+. To start a local PostgreSQL instance with Docker Compose, run this from the repository root:

```sh
docker compose up -d --wait postgres
```

Set the database connection string in your API terminal. This example uses the database configured in `compose.yml`.

```powershell
$env:QQG_DATABASE_URL = 'postgresql://qqg:qqg-local@127.0.0.1:55432/queerqueergo?sslmode=disable'
```

```sh
export QQG_DATABASE_URL='postgresql://qqg:qqg-local@127.0.0.1:55432/queerqueergo?sslmode=disable'
```

In the same terminal, apply the migrations, load fictional profiles for local use, and start the API.

```sh
cd backend
go run ./cmd/setup -demo
go run ./cmd/api
```

Without `-demo`, `go run ./cmd/setup` only applies migrations. Running with `-demo` again preserves existing data. Compose stores the database in a named volume that persists when the container stops normally.

Start the frontend in a second terminal:

```sh
cd web
npm ci
npm run dev
```

Open http://localhost:5173. The API listens on `127.0.0.1:8080` by default. Use `QQG_ADDR` for the Go listener and `QQG_API_URL` for the frontend API origin. See [the example environment file](web/.env.example).

## What works

- The Go API serves a catalog with search, filters, an editorial collection, and profiles. See the [HTTP contract](api/openapi.yaml).
- SvelteKit server-renders the editorial catalog. Visitors can switch between Cards and List, open a preview, and view the full profile. Returning restores the search parameters or opens the originating collection.
- For an end-to-end example, open “Queer Stories in Different Languages” (`Квир-истории на разных языках`), Lola's profile, and the excerpt “A Letter in Two Languages” (`Письмо на двух языках`). The local seed command reads [creators.json](backend/internal/demodata/creators.json) and [collection.json](backend/internal/demodata/collection.json).

## Local publication walkthrough

Use fictional data and a local database. Two separate pages simulate the creator and editor roles. Their pages and API require configured test tokens and a loopback connection.

Set `QQG_DEMO_AUTHOR_TOKEN` and `QQG_DEMO_EDITOR_TOKEN` to the same pair of values in the Go and SvelteKit environments. Each role needs a distinct random token of at least 32 characters. In PowerShell:

```powershell
$env:QQG_DEMO_AUTHOR_TOKEN = [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
$env:QQG_DEMO_EDITOR_TOKEN = [guid]::NewGuid().ToString('N') + [guid]::NewGuid().ToString('N')
```

Run `go run ./cmd/setup` in `backend` to apply the latest migration, then restart both services with these variables.

1. Open http://localhost:5173/demo/author. Create a profile, preview the saved revision, and submit it with consent for publication.
2. Open http://localhost:5173/demo/editor. Approve the submission or return it for changes with a reason. After approval, check `/creators/<profile-slug>` and the catalog.
3. Return to the creator page and hide the profile. Check the catalog and the direct profile URL.

Leave both demo variables unset for ordinary operation. The account-based publication workflow below uses real account ownership and manual platform verification.

## Accounts and publication

Run the database setup command before starting the API so it applies the account migrations. Set `QQG_WEB_ORIGIN` and the same `QQG_AUTH_BRIDGE_KEY` in the API and web environments to enable local username and password sign-in. A private username is separate from the public creator name. New accounts and people adding local credentials receive one-time recovery codes. Store them privately. An existing member can add local credentials after a recent sign-in and keep the same account and profile ownership. In account settings, users can change their password and end all other sessions, replace their recovery codes with their current password, sign out all sessions, or delete a member account after a recent sign-in.

On a public deployment, Google serves staff only by default, and email sign-in is disabled. Set `QQG_ENABLE_PUBLIC_GOOGLE=1` or `QQG_ENABLE_PUBLIC_EMAIL=1` in the API environment when enabling each public method. Local and staging sign-in settings continue to follow their configured providers. To enable Google sign-in, configure a Google OAuth web client with the exact callback URL, for example `http://localhost:5173/auth/callback` locally and `https://your-domain.example/auth/callback` when deployed.

| Variable | Where | Purpose |
| --- | --- | --- |
| `QQG_OIDC_ISSUER` | Go API and access command | Google issuer `https://accounts.google.com` |
| `QQG_OIDC_CLIENT_ID`, `QQG_OIDC_CLIENT_SECRET` | Go API | Web client credentials |
| `QQG_WEB_ORIGIN` | Go API and SvelteKit | Browser-facing origin without a trailing slash |
| `QQG_AUTH_BRIDGE_KEY` | Go API and SvelteKit | The same random server-side secret in both services, at least 32 characters |
| `QQG_OIDC_EDITOR_ACR` | Go API, optional | Required authentication context value for editors when configured |

Set the adapter-node `ORIGIN` to the browser-facing origin when running behind a reverse proxy. Public sign-in requires HTTPS. The default screen is `/account`. Registering with a username and password creates a member account. Members can use **My CreAuthorix profile** to create and submit a profile. A draft can include an optional JPEG or PNG photo up to 4 MiB. The server re-encodes the image without its original metadata. The photo becomes public with the approved revision. The private sign-in handoff and the session credentials are not part of the public catalog API.

### Editorial access

The editorial sign-in is available directly at `/staff/sign-in`. Share the address privately. Staff sessions must start there, even if the same identity has previously used the regular account sign-in.

After applying the migrations, provision the founder once from a trusted deployment shell. Use the exact issuer configured for sign-in and the stable OIDC subject verified for the founder's account. Use the same subject if promoting an existing editor. An email address is not an OIDC subject.

```sh
cd backend
go run ./cmd/access -subject '<founder OIDC subject>' -role founder
```

The database permits one founder and protects that identity from deletion, reassignment, and role changes. Repeating the command for the same identity is safe. Existing editors keep their access and use the dedicated sign-in. After provisioning, manage other editors from **Editorial team** in the founder's editorial workspace.

1. Ask the recipient for the invitation code in the dashboard of their existing Google-backed account. Use that code to create the invitation, then share `/staff/sign-in` privately. No email is sent.
2. The invitation is valid for seven days and is accepted when that account signs in through the staff page with MFA. Ordinary account sign-in leaves it pending. With public Google sign-in disabled, this invitation flow requires an existing Google-backed member account.
3. Cancel a pending invitation or revoke active editorial access from the team page. Revocation ends the account's sessions and restores its previous ordinary role, or member for an editor provisioned before this workflow. The account and its records are retained.

An editor session requires a signed ID token with an `amr` claim containing `mfa`, or the exact `acr` configured in `QQG_OIDC_EDITOR_ACR`. For Google, publish and verify the OAuth app and enable Authentication strength claims in Google Auth Platform. Confirm the provider supplies MFA assurance before enabling editorial access. Role changes revoke existing sessions.

An editor approves a specific version only after the author consents and the editor records that they verified the linked platform account. Verification happens outside the app in this first workflow. Contact details or proof of account control are not requested in the public-card fields. Hiding the profile removes it from the catalog and the direct profile route. Set `QQG_EDITORIAL_EMAIL` in the web environment to an inbox the editorial team checks. Published profiles then show a contact link for correction or removal requests.

New invitations require the recipient's invitation code from their account page. Ask for the code through a contact linked to their public creator profile, then send the invitation to that person. The link opens only in the selected account. Reissue older outstanding links from the queue to select their recipients. Already claimed drafts keep their owners.

### Email sign-in

Email sign-in can run alongside Google or independently. It is disabled by default on public deployments. To enable it there, set `QQG_ENABLE_PUBLIC_EMAIL=1` in the Go API environment and configure the SMTP variables below. The web server uses the same origin and bridge key for both methods.

| Variable | Purpose |
| --- | --- |
| `QQG_SMTP_ADDRESS` | Mail provider's submission host and port |
| `QQG_SMTP_MODE` | `tls` for TLS on connection or `starttls` for a mandatory TLS upgrade |
| `QQG_SMTP_USERNAME`, `QQG_SMTP_PASSWORD` | Provider-issued SMTP credentials |
| `QQG_SMTP_FROM` | Sender address verified by the provider |
| `QQG_EMAIL_CODE_KEY` | Random server-side secret with at least 32 characters, independent of the bridge key |

Codes expire after ten minutes and are consumed on successful use. After five incorrect guesses, the challenge is no longer accepted. Send quotas apply per address, per client network, and across the application. Behind a proxy, configure adapter-node's `ADDRESS_HEADER` to use a trusted header set by your proxy and restrict direct access to the Node service. SMTP errors are logged without addresses or message contents.

Email creates separate member identities. The app does not link an email sign-in to a Google account with the same address. Editorial access still requires verified OIDC editor authentication.

### Recommendations and invitations

Signed-in members can recommend an author using a public profile link, pseudonym, description, and content languages. Only editors can read the intake queue. An editor can prepare an invitation from a recommendation or start one directly, then share its link using the author's public contact channel. QueerQueerGo does not send the message itself.

Invitation links expire after seven days and can be replaced or closed. A signed-in recipient can decline or accept. Acceptance creates a private draft owned by that account. Publishing uses the regular review flow with consent for the exact revision and an editor's platform check. Recommendation sources and invitation status are shown in the editorial queue.

## Beta preparation

- [Sign-in and deployment checks](docs/beta-sign-in.md)
- [Editorial workflow and message drafts](docs/editorial-workflow.md)
- [Interface copy and translation](docs/interface-copy.md)

## Checks

```sh
(cd backend && go vet ./... && go test -short -race ./...)
(cd web && npm ci && npm run check && npm test && npm run build)
```

Set `QQG_TEST_DATABASE_URL` to a local test database, then run `go test -race -count=1 ./internal/httpapi` from `backend`. The integration tests create and remove their own schemas. GitHub Actions runs this job against a dedicated PostgreSQL 17 service.

## Release and deployment

GitHub Actions publishes a release image to GHCR after Arina merges a pull request into `main` and the Go, PostgreSQL, frontend, and container checks pass. The workflow tests both staging and production Compose configurations and records the approved image digest and matching source revision in the run summary.

- [Staging Compose](deploy/staging/compose.yml) uses a separate database. If `qqg-staging.timer` is installed, it pulls the digest recorded in `.approved-image` alongside the deployed staging configuration.
- [Production Compose](deploy/production/compose.yml) uses a dedicated PostgreSQL volume and serves the web app on `127.0.0.1:5180` behind the reverse proxy. Pull the approved digest on the VPS and set `QQG_IMAGE` and the corresponding `QQG_SOURCE_URL` in the production Compose environment. Compose applies migrations before starting the API. See the [deployment checklist](docs/privacy-deployment.md).
- If GHCR requires authentication, use a GitHub account with access to the package and a classic personal access token with `read:packages`. Run `sudo docker login ghcr.io -u YOUR_GITHUB_USERNAME` on the VPS if you pull with `sudo docker`. Enter the token when Docker prompts for a password.


Use a branch and pull request for each change. Use `feat/codex/...` for features and `bug/codex/...` for fixes.

## License and attribution

QueerQueerGo is licensed under the GNU Affero General Public License, version 3 or any later version (`AGPL-3.0-or-later`). [LICENSE](LICENSE) contains the unmodified GNU AGPL-3.0 text. A Section 7(b) attribution term applies to the original material identified in [ADDITIONAL_TERMS.md](ADDITIONAL_TERMS.md). Preserve **`Made by Arina with love <3`** in the applicable source or in the Appropriate Legal Notices. The [short-excerpt permission](ADDITIONAL_TERMS.md#short-excerpts) allows that line to be omitted for qualifying snippets. See [AUTHORS.md](AUTHORS.md) for project credits and how to add yours.

The AGPL permissions and copyleft obligations continue to apply, including commercial use, modification, forks, redistribution, and self-hosting. Donations, paid services, and subscriptions remain permitted under the license.

### Corresponding Source for network deployments

For a public deployment, set `QQG_PUBLIC_DEPLOYMENT=1` and `QQG_SOURCE_URL` in both service environments. Set `QQG_SOURCE_URL` to a public HTTP(S) URL offering the complete Corresponding Source for the version actually running, at no charge. A commit-pinned repository link or a versioned source archive can serve this purpose if it includes the covered frontend, backend, and all required build and installation material. Update this URL as part of each deployment. For forks or local modifications, point it to your version's source.

The frontend shows the configured URL in its footer and legal notice. The API also advertises it in an HTTP `Link` header. The public-deployment setting checks that the URL is configured and valid in form. Operators are responsible for checking that the URL is accessible without a fee and matches the deployed version. Local development shows the project repository when no release source URL is set.

### Third-party material

The demo profiles and work are fictional. The demo cover art was generated for the prototype. Font files retain their SIL Open Font License notices. [Nunito](web/static/fonts/OFL.txt) · [Lora](web/static/fonts/Lora-OFL.txt) · [Comfortaa](web/static/fonts/Comfortaa-OFL.txt) · [Shantell Sans](web/static/fonts/Shantell-Sans-OFL.txt) · [Google Sans](web/static/fonts/Google-Sans-OFL.txt)

The local password blocklist includes [data derived from SecLists](backend/internal/accounts/blocklist/README.md). Go and npm dependencies retain their respective upstream licenses. Project notices do not replace third-party notices. Review the licenses and include any notices required by the dependencies when distributing a packaged build.
