workflow "Matrix Testing" {
	on = "push"
	
	foreach os in ["ubuntu-latest", "windows-latest", "macos-latest"] {
		foreach node in ["16", "18", "20"] {
			job "test-node${node}-${os}" {
				runs-on = "${os}"
				step "checkout" uses = "actions/checkout@v4"
				step "setup" {
					uses = "actions/setup-node@v4"
					with {
						node-version = "${node}"
					}
				}
				step "test" run = "npm test"
			}
		}
	}
}