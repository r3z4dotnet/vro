# vrote

A jank deployment tool for when you are too lazy to set up coolify but also dont want to maunualy redeploy everytime you ship.

## How to use

you must have

- Go
- Docker (CLI must be on `$PATH`)

install 

```sh
go install tangled.org/sillyrez.tngl.sh/vrote/cmd/vrote-server@latest
go install tangled.org/sillyrez.tngl.sh/vrote/cmd/vrote-cli@latest
```

## Running the server

```sh
nohup vrote-server &
```

### Using the Server

NOTE: Your repository must have a Dockerfile

**Add Public HTTPS repo:**
```sh
vrote-cli add https://github.com/you/my-app
```

**Add Private repo via SSH deploy key:**
```sh
vrote-cli add -key ~/.ssh/deploy_key git@github.com:you/private-app.git
```

### List projects

```sh
vrote-cli list
```

### Remove a project

```sh
vrote-cli remove 1
```
