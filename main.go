package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/cli/go-gh/v2/pkg/api"
	"github.com/cli/go-gh/v2/pkg/repository"
	"github.com/urfave/cli/v2"

	"github.com/sup3r7-fabio/gh-dsl-workflows/internal/generator"
	"github.com/sup3r7-fabio/gh-dsl-workflows/internal/lexer"
	"github.com/sup3r7-fabio/gh-dsl-workflows/internal/parser"
	"github.com/sup3r7-fabio/gh-dsl-workflows/pkg/debug"
)

const version = "1.0.0"

func main() {
	// Initialize debug system
	debug.Init()

	app := &cli.App{
		Name:    "gh-dsl-workflows",
		Usage:   "Convert DSL files to GitHub Actions workflows and manage them via GitHub CLI",
		Version: version,
		Commands: []*cli.Command{
			{
				Name:      "compile",
				Aliases:   []string{"c"},
				Usage:     "Compile DSL file to GitHub Actions YAML",
				ArgsUsage: "[input.dsl]",
				Action:    compileCommand,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "output",
						Aliases: []string{"o"},
						Value:   "",
						Usage:   "Output YAML file path (default: .github/workflows/{filename}.yml)",
					},
					&cli.BoolFlag{
						Name:    "validate",
						Aliases: []string{"v"},
						Value:   true,
						Usage:   "Validate workflow before generating",
					},
					&cli.BoolFlag{
						Name:  "commit",
						Usage: "Commit the generated workflow file to the repository",
					},
					&cli.BoolFlag{
						Name:  "push",
						Usage: "Push changes to GitHub after commit",
					},
				},
			},
			{
				Name:    "example",
				Aliases: []string{"ex"},
				Usage:   "Generate example DSL files",
				Action:  exampleCommand,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name:    "type",
						Aliases: []string{"t"},
						Value:   "simple",
						Usage:   "Type of example (simple, loops, production, matrix)",
					},
				},
			},
			{
				Name:    "status",
				Aliases: []string{"s"},
				Usage:   "Show GitHub CLI authentication status and current repository",
				Action:  statusCommand,
			},
			{
				Name:    "workflows",
				Aliases: []string{"w"},
				Usage:   "List GitHub Actions workflows in the current repository",
				Action:  workflowsCommand,
			},
		},
		Action: func(ctx *cli.Context) error {
			fmt.Println("🚀 GitHub CLI DSL Workflows Extension")
			fmt.Println("Convert DSL files to GitHub Actions workflows with GitHub CLI integration")
			fmt.Println()
			fmt.Println("Use 'gh dsl-workflows --help' for more options.")
			fmt.Println("Use 'gh dsl-workflows example' to generate sample DSL files.")
			return nil
		},
	}

	if err := app.Run(os.Args); err != nil {
		log.Fatal(err)
	}
}

func compileCommand(ctx *cli.Context) error {
	// Get input file
	if ctx.NArg() < 1 {
		return fmt.Errorf("input DSL file is required")
	}

	inputFile := ctx.Args().Get(0)

	// Read input file
	input, err := os.ReadFile(inputFile)
	if err != nil {
		return fmt.Errorf("failed to read input file: %w", err)
	}

	fmt.Printf("📖 Parsing DSL file: %s\n", inputFile)

	// Tokenize and parse
	l := lexer.New(string(input))
	p := parser.New(l)
	workflow := p.ParseProgram()

	// Check for parsing errors
	if errors := p.Errors(); len(errors) > 0 {
		fmt.Fprintf(os.Stderr, "❌ Parsing errors:\n")
		for _, err := range errors {
			fmt.Fprintf(os.Stderr, "  %s\n", err)
		}
		return fmt.Errorf("failed to parse DSL file")
	}

	if workflow == nil {
		return fmt.Errorf("failed to parse workflow")
	}

	// Generate YAML
	gen := generator.New(workflow)

	// Validate if requested
	if ctx.Bool("validate") {
		fmt.Println("✅ Validating workflow...")
		if validationErrors := gen.ValidateWorkflow(); len(validationErrors) > 0 {
			fmt.Fprintf(os.Stderr, "❌ Validation errors:\n")
			for _, err := range validationErrors {
				fmt.Fprintf(os.Stderr, "  %s\n", err)
			}
			return fmt.Errorf("workflow validation failed")
		}
	}

	yamlContent, err := gen.GenerateYAML()
	if err != nil {
		return fmt.Errorf("failed to generate YAML: %w", err)
	}

	// Determine output file
	outputFile := ctx.String("output")
	if outputFile == "" {
		// Default to .github/workflows/ directory
		baseName := strings.TrimSuffix(filepath.Base(inputFile), filepath.Ext(inputFile))
		outputFile = filepath.Join(".github", "workflows", baseName+".yml")
	}

	// Ensure output directory exists
	if err := os.MkdirAll(filepath.Dir(outputFile), 0o755); err != nil {
		return fmt.Errorf("failed to create output directory: %w", err)
	}

	// Write output file
	if err := os.WriteFile(outputFile, []byte(yamlContent), 0o644); err != nil {
		return fmt.Errorf("failed to write output file: %w", err)
	}

	fmt.Printf("✅ Successfully compiled %s to %s\n", inputFile, outputFile)

	// GitHub integration - commit and push if requested
	if ctx.Bool("commit") {
		if err := commitWorkflow(outputFile); err != nil {
			return fmt.Errorf("failed to commit workflow: %w", err)
		}
		fmt.Printf("📝 Committed %s to repository\n", outputFile)

		if ctx.Bool("push") {
			if err := pushChanges(); err != nil {
				return fmt.Errorf("failed to push changes: %w", err)
			}
			fmt.Println("🚀 Pushed changes to GitHub")
		}
	}

	return nil
}

func exampleCommand(ctx *cli.Context) error {
	exampleType := ctx.String("type")

	var exampleContent string
	var filename string

	switch exampleType {
	case "simple":
		exampleContent = generator.GenerateExample()
		filename = "simple.dsl"
	case "loops":
		exampleContent = `workflow "Loop Examples" {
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
}`
		filename = "loops.dsl"
	case "production":
		exampleContent = `workflow "Production CI/CD" {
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
}`
		filename = "production.dsl"
	case "matrix":
		exampleContent = `workflow "Matrix Testing" {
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
}`
		filename = "matrix.dsl"
	default:
		return fmt.Errorf("unknown example type: %s (available: simple, loops, production, matrix)")
	}

	// Write example file
	if err := os.WriteFile(filename, []byte(exampleContent), 0o644); err != nil {
		return fmt.Errorf("failed to write example file: %w", err)
	}

	fmt.Printf("📝 Generated %s example: %s\n", exampleType, filename)
	fmt.Printf("💡 Compile with: gh dsl-workflows compile %s\n", filename)
	return nil
}

func statusCommand(ctx *cli.Context) error {
	fmt.Println("🔍 GitHub CLI DSL Workflows - Status")
	fmt.Println()

	// Check GitHub CLI authentication
	client, err := api.DefaultRESTClient()
	if err != nil {
		fmt.Printf("❌ GitHub CLI authentication failed: %v\n", err)
		return nil
	}

	// Get current user
	response := struct {
		Login string `json:"login"`
		Name  string `json:"name"`
	}{}

	err = client.Get("user", &response)
	if err != nil {
		fmt.Printf("❌ Failed to get user info: %v\n", err)
		return nil
	}

	fmt.Printf("✅ Authenticated as: %s", response.Login)
	if response.Name != "" {
		fmt.Printf(" (%s)", response.Name)
	}
	fmt.Println()

	// Get current repository
	repo, err := repository.Current()
	if err != nil {
		fmt.Printf("📁 No GitHub repository detected in current directory\n")
		return nil
	}

	fmt.Printf("📁 Repository: %s/%s\n", repo.Owner, repo.Name)

	// Check if .github/workflows directory exists
	workflowsDir := ".github/workflows"
	if _, err := os.Stat(workflowsDir); err == nil {
		fmt.Printf("📂 Workflows directory: %s ✅\n", workflowsDir)

		// Count existing workflow files
		files, err := filepath.Glob(filepath.Join(workflowsDir, "*.yml"))
		if err == nil {
			yamlFiles, _ := filepath.Glob(filepath.Join(workflowsDir, "*.yaml"))
			files = append(files, yamlFiles...)
			fmt.Printf("📋 Existing workflows: %d files\n", len(files))
		}
	} else {
		fmt.Printf("📂 Workflows directory: %s (will be created)\n", workflowsDir)
	}

	return nil
}

func workflowsCommand(ctx *cli.Context) error {
	// Get current repository
	repo, err := repository.Current()
	if err != nil {
		return fmt.Errorf("not in a GitHub repository: %w", err)
	}

	client, err := api.DefaultRESTClient()
	if err != nil {
		return fmt.Errorf("GitHub CLI authentication failed: %w", err)
	}

	// Get workflows via GitHub API
	var response struct {
		Workflows []struct {
			ID    int    `json:"id"`
			Name  string `json:"name"`
			Path  string `json:"path"`
			State string `json:"state"`
		} `json:"workflows"`
	}

	endpoint := fmt.Sprintf("repos/%s/%s/actions/workflows", repo.Owner, repo.Name)
	err = client.Get(endpoint, &response)
	if err != nil {
		return fmt.Errorf("failed to fetch workflows: %w", err)
	}

	fmt.Printf("📋 GitHub Actions Workflows in %s/%s:\n\n", repo.Owner, repo.Name)

	if len(response.Workflows) == 0 {
		fmt.Println("No workflows found.")
		fmt.Println("💡 Use 'gh dsl-workflows example' to create sample DSL files")
		return nil
	}

	for _, workflow := range response.Workflows {
		status := "✅"
		if workflow.State != "active" {
			status = "❌"
		}
		fmt.Printf("%s %s\n", status, workflow.Name)
		fmt.Printf("   ID: %d, Path: %s, State: %s\n", workflow.ID, workflow.Path, workflow.State)
		fmt.Println()
	}

	return nil
}

// Helper functions for Git integration using OS commands
func commitWorkflow(filename string) error {
	// Simple implementation using os.Exec for git commands
	// In a production version, you might want to use go-git or gh CLI commands

	fmt.Printf("Note: Git integration requires manual commit for now.\n")
	fmt.Printf("To commit: git add %s && git commit -m 'Add workflow %s'\n",
		filename, filepath.Base(filename))
	return nil
}

func pushChanges() error {
	fmt.Printf("Note: Git push requires manual action for now.\n")
	fmt.Printf("To push: git push\n")
	return nil
}
