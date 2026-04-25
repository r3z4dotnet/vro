# Vrote v1

[Where Vrote outshines](#where-vrote-outshines) • [Where Vrote lacks](#where-vrote-lacks) • [Setting up Vrote](#setting-up-vrote) • [Config Examples](#config-examples)

_A much simpler, easy-to-use, and minimal project deployment tool._

Most deployment tools are too complicated and overkill for the average ~~b2b ai saas vibecoded app~~ developer’s projects. Vrote aims to fix that.

---

## ⚠️ Important Note

This tool is intentionally **not secure**. It does not perform any sandboxing on deployments.

Don’t worry—if your projects don’t expose shell access, you’ll be fine. (So don’t do that.)

---

## Where Vrote outshines

- Extremely simple
- File-based config only
- Uses your system as-is

### What that means:

- If your project works locally, it will work with this tool (as long as the required build tools and dependencies are installed)
- Very easy to set up
- Private repos work without additional apps if you already have access

---

## Where Vrote lacks

- No sandboxing
- No reproducibility guarantees
- No advanced deployment features

If that’s a problem, use something like Coolify.

---

## Setting up Vrote

Make sure you’re setting this up on the server where you want your projects deployed.

Also ensure all required tools (like npm, Python, etc.) are installed.

### Installing Vrote

1. Install Go using their [binaries](https://go.dev/doc/install) or your package manager
   (Google the command for your distro. Example for Debian: `sudo apt install golang`)
2. Run:

   ```bash
   go install https://tangled.org/sillyrez.tngl.sh/vrote/
   ```

---

### Setting up a config

Check out the [Config Examples](#config-examples) and either choose one or create your own.

If you have no idea what you’re doing, ask an AI to generate a deployment config using the [configuration schema](`assets/projects.schema.json`) (paste the schema into your prompt).

Paste your config into:

```bash
~/.vrote/projects.json
```

Use `nano` or any editor you prefer.

---

### Running Vrote

Run:

```bash
vrote
```

That’s it.

Note: it will stop when you close the terminal. You may want to run it as a service.

---

### Setting Vrote up as a service

We’ll use systemd (default on most Linux systems).

Create:

```bash
/etc/systemd/system/vrote.service
```

Paste:

```ini
[Unit]
Description=Run Vrote! The minimal project deployment tool.
After=network.target

[Service]
Type=simple
ExecStart=/home/<USERNAME>/go/bin/vrote
Restart=no
User=<USERNAME>
Environment=PATH=/usr/bin:/bin:/home/<USERNAME>/go/bin
WorkingDirectory=/home/<USERNAME>

[Install]
WantedBy=multi-user.target
```

Replace `<USERNAME>` with your actual user.

If unsure, run:

```bash
whoami
```

Then run:

```bash
sudo systemctl daemon-reexec
sudo systemctl daemon-reload

sudo systemctl enable vrote
sudo systemctl start vrote
```

Check status:

```bash
systemctl status vrote
```

If you update your config:

```bash
sudo systemctl restart vrote
```

---

### Debugging

If it doesn’t work, restart it:

```bash
sudo systemctl restart vrote
```

Still broken?

```bash
journalctl -u vrote -n 100
```

Check the logs. If you don’t understand the issue, use an AI or fix your config.

---

## Config Examples

### Simple Frontend App

```json
{
  "$schema": "https://sillyrez.tngl.sh/vrote/assets/projects.schema.json",
  "projects": [
    {
      "name": "tempelate astro frontend",
      "gitSource": "https://github.com/chrismwilliams/astro-theme-cactus.git",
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
