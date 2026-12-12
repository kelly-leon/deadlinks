# deadlinks

Blazing-fast CLI to find dead links in your Markdown docs. Perfect for CI/CD.
<img width="568" height="215" alt="image" src="https://github.com/user-attachments/assets/a65f0d7f-88e7-453b-84f2-2c53c4fc395b" />


## Why use this?
Broken links in your README look unprofessional. Manually checking them is tedious.
`deadlinks` scans your entire repo, extracts every URL, and pings them concurrently. 
## Use in GitHub Actions (CI)

## Install
    go install github.com/kelly-leon/deadlinks@latest

## Usage
    deadlinks              # Scan current directory
    deadlinks --root ./docs # Scan specific folder
    deadlinks --ci         # Exit 1 if any dead links are found (CI mode)

Add this step to your `.github/workflows/ci.yml` to automatically fail PRs that contain dead links:

```yaml
- name: Check for dead links
  run: |
    go install github.com/kelly-leon/deadlinks@latest
    deadlinks --ci
