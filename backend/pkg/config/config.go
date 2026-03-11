package config

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/joho/godotenv"
)

type Config struct {
	// Server
	Port string
	Env  string

	// Database
	DBDriver     string
	DBPath       string // For SQLite
	DatabaseURL  string // For PostgreSQL

	// JWT
	JWTSecret     string
	JWTExpiry     time.Duration
	RefreshExpiry time.Duration

	// Google OAuth
	GoogleCredentialsFile string
	GoogleClientID        string
	GoogleClientSecret    string
	GoogleRedirectURL     string

	// Rippling
	RipplingAPIKey    string
	RipplingCompanyID string

	// GitHub
	GitHubToken string
	GitHubOrg   string

	// AI Provider
	AIProvider   string // "claude" or "openai"
	ClaudeCLIPath string
	OpenAIAPIKey  string
	OpenAIModel   string

	// GitHub PR (for terraform generation)
	GitHubRepo string

	// Google Workspace Admin Directory
	GoogleServiceAccountFile string
	GoogleAdminEmail         string
	GoogleDomain             string

	// Workspace Group-Based Authorization
	WorkspaceAdminGroup            string
	WorkspaceGroupDomain           string
	WorkspaceGroupNamingPattern    string

	// NATS
	NatsURL string

	// Revocation
	GoogleGroupAutoRevoke bool

	// CORS
	CORSAllowedOrigins string

	// Terraform Sync
	TerraformDir              string `env:"TERRAFORM_DIR" default:"../terraform/environments/dev"`
	TerraformSyncInterval     time.Duration
	TerraformAutoCreateApps   bool   `env:"TERRAFORM_AUTO_CREATE_APPS" default:"true"`
	TerraformSyncDryRun       bool   `env:"TERRAFORM_SYNC_DRY_RUN" default:"false"`
	TerraformBinary           string `env:"TERRAFORM_BINARY" default:"terraform"`
	TerraformWebhookSecret    string

	// Drift Detection
	DriftScanEnabled  bool
	DriftScanInterval time.Duration
}

func Load() *Config {
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	jwtExpiry, err := time.ParseDuration(getEnv("JWT_EXPIRY", "15m"))
	if err != nil {
		jwtExpiry = 15 * time.Minute
	}

	refreshExpiry, err := time.ParseDuration(getEnv("REFRESH_EXPIRY", "24h"))
	if err != nil {
		refreshExpiry = 24 * time.Hour
	}

	terraformSyncInterval, err := time.ParseDuration(getEnv("TERRAFORM_SYNC_INTERVAL", "5m"))
	if err != nil {
		terraformSyncInterval = 5 * time.Minute
	}

	driftScanInterval, err := time.ParseDuration(getEnv("DRIFT_SCAN_INTERVAL", "30m"))
	if err != nil {
		driftScanInterval = 30 * time.Minute
	}

	cfg := &Config{
		Port:                  getEnv("PORT", "8080"),
		Env:                   getEnv("ENV", "development"),
		DBDriver:              getEnv("DB_DRIVER", "postgres"),
		DBPath:                getEnv("DB_PATH", "./gatekeeper.db"),
		DatabaseURL:           getEnv("DATABASE_URL", "postgres://gatekeeper:"+getEnv("POSTGRES_PASSWORD", "development")+"@localhost:5432/gatekeeper?sslmode=disable"),
		JWTSecret:             getEnv("JWT_SECRET", ""),
		JWTExpiry:             jwtExpiry,
		RefreshExpiry:         refreshExpiry,
		GoogleCredentialsFile: getEnv("GOOGLE_CREDENTIALS_FILE", ""),
		GoogleClientID:        getEnv("GOOGLE_CLIENT_ID", ""),
		GoogleClientSecret:    getEnv("GOOGLE_CLIENT_SECRET", ""),
		GoogleRedirectURL:     getEnv("GOOGLE_REDIRECT_URL", "http://localhost:8080/api/v1/auth/google/callback"),
		RipplingAPIKey:        getEnv("RIPPLING_API_KEY", ""),
		RipplingCompanyID:     getEnv("RIPPLING_COMPANY_ID", ""),
		GitHubToken:           getEnv("GITHUB_TOKEN", ""),
		GitHubOrg:             getEnv("GITHUB_ORG", ""),
		AIProvider:            getEnv("AI_PROVIDER", "claude"),
		ClaudeCLIPath:         getEnv("CLAUDE_CLI_PATH", "claude"),
		OpenAIAPIKey:          getEnv("OPENAI_API_KEY", ""),
		OpenAIModel:           getEnv("OPENAI_MODEL", "gpt-4o"),
		GitHubRepo:            getEnv("GITHUB_REPO", "gatekeeper"),
		GoogleServiceAccountFile: getEnv("GOOGLE_SERVICE_ACCOUNT_FILE", ""),
		GoogleAdminEmail:         getEnv("GOOGLE_ADMIN_EMAIL", ""),
		GoogleDomain:             getEnv("GOOGLE_DOMAIN", ""),

		// Workspace Group-Based Authorization
		WorkspaceAdminGroup:            getEnv("WORKSPACE_ADMIN_GROUP", "gatekeeper-admins"),
		WorkspaceGroupDomain:           getEnv("WORKSPACE_GROUP_DOMAIN", getEnv("GOOGLE_DOMAIN", "")),
		WorkspaceGroupNamingPattern:    getEnv("WORKSPACE_GROUP_NAMING_PATTERN", "<app>-<role>"),

		NatsURL:               getEnv("NATS_URL", "nats://localhost:4222"),
		GoogleGroupAutoRevoke: getEnv("GOOGLE_GROUP_AUTO_REVOKE", "false") == "true",

		CORSAllowedOrigins:      getEnv("CORS_ALLOWED_ORIGINS", "http://localhost:3000"),

		// Terraform Sync
		TerraformDir:              getEnv("TERRAFORM_DIR", "../terraform/environments/dev"),
		TerraformSyncInterval:     terraformSyncInterval,
		TerraformAutoCreateApps:   getEnv("TERRAFORM_AUTO_CREATE_APPS", "true") == "true",
		TerraformSyncDryRun:       getEnv("TERRAFORM_SYNC_DRY_RUN", "false") == "true",
		TerraformBinary:           getEnv("TERRAFORM_BINARY", "terraform"),
		TerraformWebhookSecret:    getEnv("TERRAFORM_WEBHOOK_SECRET", ""),

		// Drift Detection
		DriftScanEnabled:  getEnv("DRIFT_SCAN_ENABLED", "false") == "true",
		DriftScanInterval: driftScanInterval,
	}

	// Resolve TerraformDir to absolute path
	if absPath, err := filepath.Abs(cfg.TerraformDir); err == nil {
		cfg.TerraformDir = absPath
	}

	// Load Google credentials from JSON file if provided
	if cfg.GoogleCredentialsFile != "" {
		if err := cfg.loadGoogleCredentialsFile(); err != nil {
			log.Printf("Warning: failed to load Google credentials file: %v", err)
		}
	}

	return cfg
}

func (c *Config) IsDevelopment() bool {
	return c.Env == "development"
}

func (c *Config) IsProduction() bool {
	return c.Env == "production"
}

func (c *Config) loadGoogleCredentialsFile() error {
	data, err := os.ReadFile(c.GoogleCredentialsFile)
	if err != nil {
		return err
	}

	var creds struct {
		Web struct {
			ClientID     string   `json:"client_id"`
			ClientSecret string   `json:"client_secret"`
			RedirectURIs []string `json:"redirect_uris"`
		} `json:"web"`
		Installed struct {
			ClientID     string   `json:"client_id"`
			ClientSecret string   `json:"client_secret"`
			RedirectURIs []string `json:"redirect_uris"`
		} `json:"installed"`
	}
	if err := json.Unmarshal(data, &creds); err != nil {
		return err
	}

	// Prefer "web" credentials, fall back to "installed"
	clientID := creds.Web.ClientID
	clientSecret := creds.Web.ClientSecret
	if clientID == "" {
		clientID = creds.Installed.ClientID
		clientSecret = creds.Installed.ClientSecret
	}

	if clientID != "" {
		c.GoogleClientID = clientID
		c.GoogleClientSecret = clientSecret
		log.Printf("Loaded Google credentials from %s", c.GoogleCredentialsFile)
	}

	return nil
}

func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// Database configuration methods
func (c *Config) GetDBDriver() string {
	return c.DBDriver
}

func (c *Config) GetDBPath() string {
	return c.DBPath
}

func (c *Config) GetDatabaseURL() string {
	return c.DatabaseURL
}
