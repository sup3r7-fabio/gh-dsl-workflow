// GitHub Actions DSL Example
// This file demonstrates the syntax for defining GitHub Actions workflows

workflow "CI Pipeline" {
    on = "push"
    
    job "build" {
        runs-on = "ubuntu-latest"
        
        step "Checkout" uses = "actions/checkout@v3"
        
        step "Setup Go" {
            uses = "actions/setup-go@v3"
            with {
                go-version = "1.19"
            }
        }
        
        step "Build" run = "go build ./..."
        
        step "Test" {
            run = "go test ./..."
            env {
                CGO_ENABLED = "0"
                GOOS = "linux"
            }
        }
    }
    
    job "deploy" {
        runs-on = "ubuntu-latest"
        needs = "build"
        if = "github.ref == 'refs/heads/main'"
        
        step "Deploy" run = "echo 'Deploying application...'"
    }
}

// Matrix build example (for future enhancement):
// job "test-matrix" {
//     runs-on = "ubuntu-latest"
//     strategy {
//         matrix {
//             go-version = ["1.18", "1.19", "1.20"]
//             os = ["ubuntu-latest", "windows-latest", "macos-latest"]
//         }
//     }
//     step "Test" run = "go test ./..."
// }

// Environment variables example:
// workflow "Production Deploy" {
//     env {
//         NODE_ENV = "production"
//         API_URL = "https://api.example.com"
//     }
//     // ... jobs
// }

// Advanced triggers example (for future enhancement):
// workflow "PR Checks" {
//     on {
//         pull_request {
//             branches = ["main", "develop"]
//             paths = ["src/**", "**.go"]
//         }
//         push {
//             branches = ["main"]
//         }
//     }
//     // ... jobs
// }
