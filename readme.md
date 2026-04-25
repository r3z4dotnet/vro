# Vrote v1

A minimal Coolify-like tool focused only on deploying and auto-redeploying projects.

for this reason all deployments will be done thro the `~/.vrote/projects.json` file...

note: this is not ment to be secure... there is no use of docker or such containerization (why?)

example:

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
