# Contributing

Each project or skill is one YAML file: `entries/projects/<slug>.yaml` or
`entries/skills/<slug>.yaml`. The slug is lowercase words joined by `-`, at most
60 characters. `README.md` and `directory.json` are generated from these files,
so do not edit them.

## Criteria

- It is an AI project, or a skill an AI agent can load.
- The link works and leads to the project or skill itself.
- A project with a repo had a commit in the last year.
- `install` only installs from the entry's own `repo`. Reviewers read the command
  and the skill's scripts at `reviewed_commit` before merging, because people
  copy it into a terminal.
- Every fact was checked against its source. When a license cannot be told, say
  `unclear` and write what you found. Do not guess.
- The summary says what it does in one plain sentence, with no hype.

Pricing: `free` means the project itself sells nothing. `freemium` means it is free to use and
the same project also sells a plan, a hosted service or an enterprise edition.
A companion product sold under its own name does not count.
`paid` has no free plan. `usage` is pay per use.

Agents: name the ones the skill's repo says it supports. If it names none, use the
ones the installer in `install` says it supports.

`using`, `tested` and `verdict` are Arthur's to set. New entries are `listed`.

## Fields

| field | project | skill | rule |
|---|---|---|---|
| `name` | required | required | one line, 1 to 60 characters |
| `category` | required | required | a category of that type, listed below |
| `url` | required | required | http or https, unique per type |
| `repo` | optional | required | the repository root |
| `path` | no | optional | the skill's folder inside `repo`; leave out for the root |
| `summary` | required | required | one line, 1 to 160 characters |
| `audience` | required | required | one or more audiences; `everyone` stands alone |
| `license` | see below | required | SPDX id, `A OR B`, `A AND B`, `custom` or `unclear` |
| `license_note` | optional | optional | up to 120 characters; required with `custom` and `unclear` |
| `license_file` | no | optional | the skill's own license file inside `repo` |
| `open_source` | required | no | `true` needs an SPDX `license` |
| `pricing` | required | no | `free`, `freemium`, `paid` or `usage` |
| `status` | required | required | `using`, `tested` or `listed` |
| `verdict` | optional | optional | only with `using` or `tested`; up to 200 characters |
| `reviewed_at` | required | required | the day you checked the facts, YYYY-MM-DD |
| `last_commit` | with `repo` | required | YYYY-MM-DD; only with `repo` |
| `reviewed_commit` | optional | required | first 12 hex characters of the commit; needs `repo` |
| `agents` | no | required | names such as `Claude Code`, up to 40 characters each |
| `install` | no | required | one line, up to 300 characters |
| `runs_scripts` | no | required | `true` when the skill ships code the agent is told to run |
| `affiliated` | optional | optional | `true` for Arthur's own; default `false` |

A project leaves `license` out only when it is closed source; it then has
`open_source: false`. SPDX ids are case sensitive and listed in
`internal/entry/spdx.txt`.

Audiences: `developer`, `creator`, `business`, `researcher`, `everyone`.

Project categories: `models`, `assistants`, `coding-agents`, `agent-frameworks`,
`mcp`, `rag`, `training`, `inference`, `evals`, `image-video`, `voice-audio`,
`productivity`.

Skill categories: `engineering`, `data`, `writing`, `marketing`, `design`,
`documents`, `research`, `security-ops`.

The site hides a category with fewer than 3 entries.

## Commands

Run them from the repository root.

```sh
go run ./cmd/awesome validate          # check every entry
go run ./cmd/awesome generate          # write README.md and directory.json
go run ./cmd/awesome generate -check   # fail if those two are out of date
go run ./cmd/awesome check             # look at links and repositories
```

`check` never edits an entry. It reads `GITHUB_TOKEN` if set, for a higher API
limit. `-out report.md` writes the report to a file.

## Weekly check

`.github/workflows/check.yml` runs `check` once a week and keeps one issue named
"Weekly entry check". GitHub turns scheduled workflows off after 60 days without
repository activity; turn it back on in the Actions tab.

## Licenses

Code is MIT (`LICENSE`). Entries and generated files are CC0-1.0
(`LICENSE-DATA`). By contributing you agree to these.
