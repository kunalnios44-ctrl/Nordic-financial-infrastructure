# NFI Executive Overview — Phase 1

Static, read-only GitHub Pages dashboard for `kunalnios44-ctrl/Nordic-financial-infrastructure`.

## Publish with GitHub Pages
1. Open repository **Settings → Pages**.
2. Select **Deploy from a branch**.
3. Choose branch `main` and folder `/dashboard`.
4. Save and wait for deployment.

Expected URL: https://kunalnios44-ctrl.github.io/Nordic-financial-infrastructure/

## Public data sources
- Repository metadata: `GET /repos/{owner}/{repo}`
- Latest commit: `GET /repos/{owner}/{repo}/commits?per_page=1`
- Latest workflow: `GET /repos/{owner}/{repo}/actions/runs?per_page=1`
- Workflow jobs: `GET /repos/{owner}/{repo}/actions/runs/{run_id}/jobs`

No personal access token, secret, backend service, or write permission is used.

## Boundaries
Workflow status, jobs, repository metadata and latest commit are fetched from GitHub at page load and refresh. Country/currency coverage and engineering-scope descriptions are static labels aligned with the repository inventory. API failures are shown rather than replaced with fake green status. This dashboard does not execute payments, claim live bank connectivity, or prove end-to-end production banking workflows. The public API health endpoint is not probed because no deployed API URL has been established.

Presentation layer only; no Go application changes.