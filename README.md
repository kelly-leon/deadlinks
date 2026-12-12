# deadlinks

Blazing-fast CLI to find dead links in your Markdown docs. Perfect for CI/CD.

## Why use this?
Broken links in your README look unprofessional. Manually checking them is tedious.
`deadlinks` scans your entire repo, extracts every URL, and pings them concurrently. 

## Install
    go install github.com/kelly-leon/deadlinks@latest

## Usage
    deadlinks              # Scan current directory
    deadlinks --root ./docs # Scan specific folder
    deadlinks --ci         # Exit 1 if any dead links are found (CI mode)
