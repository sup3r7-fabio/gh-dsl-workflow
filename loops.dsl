workflow "Loop Examples" {
	on = "push"
	
	// For loop with range
	for i in range(1..3) {
		job "build-${i}" {
			runs-on = "ubuntu-latest"
			step "checkout" uses = "actions/checkout@v4"
			step "build" run = "echo 'Building version ${i}'"
		}
	}
	
	// Foreach loop with environments
	foreach env in ["dev", "staging", "prod"] {
		job "deploy-${env}" {
			runs-on = "ubuntu-latest"
			needs = ["build-1_1", "build-2_2", "build-3_3"]
			step "deploy" run = "deploy to ${env}"
		}
	}
}