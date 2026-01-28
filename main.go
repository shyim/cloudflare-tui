package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/shyim/cloudflare-tui/internal/app"
	"github.com/shyim/cloudflare-tui/internal/config"
)

func main() {
	// Parse command line flags
	profileName := flag.String("profile", "", "Profile name to use")
	addProfile := flag.String("add-profile", "", "Add a new profile with the given name")
	listProfiles := flag.Bool("list-profiles", false, "List all profiles")
	setDefault := flag.String("set-default", "", "Set the default profile")
	removeProfile := flag.String("remove-profile", "", "Remove a profile")
	flag.Parse()

	// Load config
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// Handle profile management commands
	if *listProfiles {
		if len(cfg.Profiles) == 0 {
			fmt.Println("No profiles configured.")
			fmt.Println("\nAdd a profile with: cloudflare-tui -add-profile <name>")
		} else {
			fmt.Println("Profiles:")
			for _, p := range cfg.Profiles {
				marker := "  "
				if p.Name == cfg.DefaultProfile {
					marker = "* "
				}
				fmt.Printf("%s%s\n", marker, p.Name)
			}
		}
		return
	}

	if *addProfile != "" {
		fmt.Print("Enter API token: ")
		var token string
		fmt.Scanln(&token)
		if token == "" {
			log.Fatal("Token cannot be empty")
		}
		cfg.AddProfile(config.Profile{
			Name:  *addProfile,
			Token: token,
		})
		if len(cfg.Profiles) == 1 {
			cfg.DefaultProfile = *addProfile
		}
		if err := cfg.Save(); err != nil {
			log.Fatalf("Failed to save config: %v", err)
		}
		fmt.Printf("Profile '%s' added successfully.\n", *addProfile)
		return
	}

	if *setDefault != "" {
		if cfg.GetProfile(*setDefault) == nil {
			log.Fatalf("Profile '%s' not found", *setDefault)
		}
		cfg.DefaultProfile = *setDefault
		if err := cfg.Save(); err != nil {
			log.Fatalf("Failed to save config: %v", err)
		}
		fmt.Printf("Default profile set to '%s'.\n", *setDefault)
		return
	}

	if *removeProfile != "" {
		if !cfg.RemoveProfile(*removeProfile) {
			log.Fatalf("Profile '%s' not found", *removeProfile)
		}
		if err := cfg.Save(); err != nil {
			log.Fatalf("Failed to save config: %v", err)
		}
		fmt.Printf("Profile '%s' removed.\n", *removeProfile)
		return
	}

	// Determine which token to use
	var token string

	// Priority: CLI flag > env var > config file
	if *profileName != "" {
		profile := cfg.GetProfile(*profileName)
		if profile == nil {
			log.Fatalf("Profile '%s' not found", *profileName)
		}
		token = profile.Token
	} else {
		// Load .env file if it exists
		_ = godotenv.Load()

		token = os.Getenv("CLOUDFLARE_API_TOKEN")
		if token == "" {
			profile := cfg.GetDefaultProfile()
			if profile != nil {
				token = profile.Token
			}
		}
	}

	if token == "" {
		configPath, _ := config.ConfigPath()
		fmt.Println("No API token found.")
		fmt.Println("\nYou can configure a token in one of these ways:")
		fmt.Println("  1. Add a profile:  cloudflare-tui -add-profile <name>")
		fmt.Println("  2. Set env var:    export CLOUDFLARE_API_TOKEN=<token>")
		fmt.Println("  3. Use .env file:  CLOUDFLARE_API_TOKEN=<token>")
		fmt.Printf("\nConfig file location: %s\n", configPath)
		os.Exit(1)
	}

	application, err := app.New(token)
	if err != nil {
		log.Fatalf("Failed to create application: %v", err)
	}

	if err := application.Run(); err != nil {
		log.Fatalf("Application error: %v", err)
	}
}
