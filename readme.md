# Vrote v1

[Why Vrote?](#Why-Vrote?)

A crap ton simple, easy to use, minimal and reliable project deployinh tool.

---

## ⚠️ Important Note

This tool is intentionally **not secure**. It doesnt do any sandboxing on any deployements.

fret not.. aslong as all the projects you deploy have no way to expose shell access. you will be fine

---

## Why Vrote?

Because most deployment tools are overkill.

Vrote is:

- Extremely simple
- File-based config only
- Uses your system as-is

### What that means:

- If your project works locally, it works using the tool (as long as build tool and all are installed)
- extreamly easy to set up

### Trade-offs:

- No isolation
- No reproducibility guarantees
- No advanced deployment features

If that’s a problem, go use something like Coolify.

---

## Config Examples

### Simple Frontend App

```json
{
  "$schema": "https://sillyrez.tngl.sh/vrote/assets/projects.schema.json",
  "projects": [
    {
      "name": "frontend",
      "gitSource": "https://github.com/user/site.git",
      "installCommand": "npm install",
      "buildCommand": "npm run build",
      "staticDeployment": true,
      "buildOutputFolder": "dist",
      "port": 4173,
      "autoDeployRegex": ".*"
    }
  ]
}
```

---

## Config Breakdown

| Field               | Description                             |
| ------------------- | --------------------------------------- |
| `name`              | Project identifier                      |
| `gitSource`         | Git repo URL                            |
| `installCommand`    | Runs after cloning (e.g. `npm install`) |
| `buildCommand`      | Builds the project                      |
| `staticDeployment`  | Serve built static files                |
| `buildOutputFolder` | Folder to serve (e.g. `dist`)           |
| `port`              | Port to run on                          |
| `autoDeployRegex`   | Regex for triggering redeploys          |

---

## Notes

- Private repos work **as long as your system can access them**
- No auth handling is done by Vrote
- No environment management
- No secrets handling

---

## Philosophy

Vrote exists for one reason:

> Deploy fast, with zero setup, using what you already have.

Nothing more.

---

If you want, I can also:

- Add backend support safely (still minimal)
- Define the JSON schema properly
- Turn this into a README that actually sells the tool
- Add CLI usage docs

Just say.
