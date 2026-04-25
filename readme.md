# Vrote v1

[Where Vrote outshines](#where-vrote-outshines) [Where Vrote lacks](#where-vrote-lacks) [Setting up Vrote](#setting-up-vrote) [Config Examples](#config-examples)

_A much simpler, easy-to-use, and minimal project deployment tool._

Most deployment tools are too complicated and an overkill for the average ~~b2b ai saas vibecoded app~~ developer’s projects. Vrote aims to solve this.

---

## ⚠️ Important Note

This tool is intentionally **not secure**. It does not perform any sandboxing on deployments.

Don’t worry. As long as the projects you deploy have no way to expose shell access, you’ll be fine. (So please don’t do that.)

---

## Where Vrote outshines

- Extremely simple
- File-based config only
- Uses your system as-is

### What that means:

- If your project works locally, it will work with this tool (as long as the build tools and dependencies are installed)
- Extremely easy to set up
- Private repos work without additional apps if you already have access

---

## Where Vrote lacks

- No sandboxing
- No reproducibility guarantees
- No advanced deployment features

If that’s a problem, use something like Coolify.

---

## Setting up Vrote

make sure you are seting this up on the server you want to have your projects deployed on.

also make sure all tools you need like npm, python etc are installed

### installing vrote

1. Install GO using their [binaries](https://go.dev/doc/install) or using your package manager (google the command for your distro, example for debain: `sudo apt install golang`)
2. run `go install https://tangled.org/sillyrez.tngl.sh/vrote/`

### setting up a config

check out some of the [Config Examples](#config-examples), and either chose one of them or make your own

if you have no clue what you are doing then ask your ai agent to generate a deployment config using this schema `assets/projects.schema.json` (paste the schema in your prompt)

paste the config in `~/.vrote/projects.json` using `nano` or any similar tool

### runing Vrote

run `vrote`... yea thats it

this will stop when you close the window/terminal so look have a look at turing it into a service:

### setting vrote up as a service

we will use systemd (linux systems will have this by default) as its the most popular (for non unix sytems have a look at google):

paste the following

```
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

in `/etc/systemd/system/vrote.service` or a similar tool (make sure you use sudo, eg: `sudo nano /etc/systemd/system/vrote.service`)

make sure to replace every `<USERNAME>` with the user you want to run vrote in.

if you are not sure of the user, the simplest way would be to run it in your user (check it using `whoami`)

after that run the following

```bash
sudo systemctl daemon-reexec
sudo systemctl daemon-reload

sudo systemctl enable vrote
sudo systemctl start vrote
```

check its working using `systemctl status vrote` or checking the links

if you make changes to the project config file then run `sudo systemctl restart vrote`, it will take some time to start

### debuging

if it dosnt work first try restarting it using `sudo systemctl restart vrote`

if still not working then run `journalctl -u vrote -n 100` and see whats wrong, if you dont know what it is then ask chatgpt/any ai and either fix your config or contact me.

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
