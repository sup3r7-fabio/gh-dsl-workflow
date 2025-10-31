workflow "Production CI/CD" {
	on = "push"
	
	env {
		NODE_VERSION = "18"
		REGISTRY = "ghcr.io"
	}
	
	job "test" {
		runs-on = "ubuntu-latest"
		step "checkout" uses = "actions/checkout@v4"
		step "setup-node" {
			uses = "actions/setup-node@v4"
			with {
				node-version = "${{ env.NODE_VERSION }}"
				cache = "npm"
			}
		}
		step "install" run = "npm ci"
		step "test" run = "npm test"
		step "lint" run = "npm run lint"
	}
	
	foreach env in ["staging", "production"] {
		job "deploy-${env}" {
			runs-on = "ubuntu-latest"
			needs = "test"
			if = "github.ref == 'refs/heads/main'"
			env {
				ENVIRONMENT = "${env}"
			}
			step "deploy" {
				run = "echo 'Deploying to ${env}'"
				env {
					DEPLOY_TOKEN = "${{ secrets.DEPLOY_TOKEN }}"
				}
			}
		}
	}
}