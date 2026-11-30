# Phishing Club lab: setup, testing and restore

This repository is a copy of the upstream project phishingclub/phishingclub with these additions: the AI assistant, API keys saved from the dashboard, the campaign Results pages, and email prefill on lure links.

Use it only on systems and domains you own or have written authorization to test.

## Documents in this repo

- `LAB_RUNBOOK.md` (this file): setup, testing, limits and restore.
- `DOCKER_BUILD_AI_ASSISTANT.md`: build steps and AI assistant checks.
- `IMPLEMENTATION_STEPS.md`: the first scaffold roadmap. Its status lines are out of date.

## What changed

Backend (Go)
- AI assistant chat and actions, with Claude and DeepSeek providers (`backend/controller/aiassistant*.go`).
- API keys saved from Settings > AI Assistant, stored in the options table, with `.env` as fallback (`backend/service/optionAIKeys.go`). The option API never returns key values.
- Mirror setup (`configure_proxy`): builds the proxy YAML for a mirrored site (`mirrorProxyConfig` in `backend/controller/aiassistant_actions.go`). It captures the login username, password and Set-Cookie, and fills the login email field.
- Proxy (`backend/proxy/proxy.go`): reads an `email` parameter from the lure link and uses it for the `{{.Email}}` template variable. Without it, the recipient's email is used.

Frontend (SvelteKit)
- `/results`: list of campaigns with submission and recipient counts.
- `/results/[id]`: Captured credentials (Delete per submission) and Recipient links (search, paging, copy).
- Campaign wizard: step 5 explains the per-recipient links.
- Settings > AI Assistant tab (`frontend/src/routes/settings/panels/AIKeys.svelte`).
- `frontend/src/lib/utils/captures.js`: groups capture events into submissions.

## Run the lab

1. Install Docker with WSL 2 on Windows.
2. From the repo root, optionally create `.env` (see API keys below), then run:

   ```
   docker compose up -d --build
   ```

3. Open the admin UI at `https://127.0.0.1:8003`. The backend API is at `https://127.0.0.1:8002`.
4. Lab domains must resolve to this PC. Add lines like this to `C:\Windows\System32\drivers\etc\hosts`:

   ```
   127.0.0.1 lab-wizard-test.test
   ```

   The proxy ports (80 and 443) are bound to 127.0.0.1.

## API keys

- Option A: Settings > AI Assistant. Paste a Claude or DeepSeek key and click Save Key. A dashboard key takes priority over `.env` and can be replaced or removed at any time.
- Option B: `.env` in the repo root:

  ```
  CLAUDE_API_KEY=...
  DEEPSEEK_API_KEY=...
  ```

Keys are stored in plain text in the database. Anyone with database access, and any backup that includes it, can read them.

## Run a test campaign

1. Start the campaign wizard. Choose the page to mirror (for example `https://techgod.space/test/`) and a lab domain.
2. Launch it. The wizard creates the campaign with submitted data saved, mirrors the site, adds recipients and launches the campaign.
3. Get the links: open Results, choose the campaign, go to Recipient links and click Copy.
4. Lure link forms:

   ```
   https://lab-wizard-test.test/?id=<recipient id>
   https://lab-wizard-test.test/?id=<recipient id>&email=person@lab-wizard-test.test
   ```

   - Use `&` for the second parameter, not a second `?`.
   - Write a `+` in an email as `%2B`, because `+` in a URL is read as a space.
   - With an email in the link, the username field shows that email. Without one, it shows the recipient's email.
5. Open the link, check the username field, type any password and submit. The submission appears under Captured credentials. Delete removes that submission.

Campaigns created before the save-submitted-data fix can show submissions with no values. Check the campaign or create a new one through the wizard.

## Known limits

- Results show URL-encoded values (`%40` for `@`, `%21` for `!`) because the capture reads the raw form body. Decoding is not done yet.
- Cookie capture stores only the first Set-Cookie header of the login response.
- Username capture needs a form field whose name contains `user`, `email`, `login` or `mail`.
- The email prefill fills the first input named `email`, `username`, `login` or `user`, or the first input of type `email`. Other sites may need a different selector in the mirror's proxy YAML.
- If a before-landing page redirects, the `email` parameter is lost, because the redirect carries only `id` and `state`.
- Opening Results loads events for every campaign, which can be slow with many campaigns.
- Deleting submissions is refused for closed or program-managed campaigns.
- The lab domain restriction to `.test` was relaxed during testing and still needs to be restored.
- Not yet tested in a browser: the Results delete button end to end, and the 10-minute IP allow-list window.

## Restore on a new machine

1. Clone the private repo: `git clone https://github.com/Techgodcyber/phishingclub-ai-lab.git`. The default branch `main` holds the same work as the `ai-lab-backup` branch.
2. Copy these from the local backup. They are not in git:
   - `.env` into the repo root.
   - The `dev` folder into `backend/.dev` (database, certificates and assets).
3. Start the stack as in "Run the lab".

The local backup contains a private key and the database. Keep it private.

## Remotes and safety

- `origin` is the upstream project phishingclub/phishingclub. Do not push there.
- `backup` is the private GitHub repo that holds this work.
- Never commit `.env`, `backend/.dev/`, database files, keys or captured data. Git ignores them in this repo; keep it that way.
- Captured cookies and passwords are sensitive. Do not replay captured session cookies, and delete captures when a test ends.
