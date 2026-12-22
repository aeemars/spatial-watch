package config

import (
	"testing"
)

func TestCleanMongoURI(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "already clean",
			input:    "mongodb+srv://user:pass@cluster.mongodb.net/db",
			expected: "mongodb+srv://user:pass@cluster.mongodb.net/db",
		},
		{
			name:     "double quotes",
			input:    `"mongodb+srv://user:pass@cluster.mongodb.net/db"`,
			expected: "mongodb+srv://user:pass@cluster.mongodb.net/db",
		},
		{
			name:     "single quotes",
			input:    `'mongodb://localhost:27017'`,
			expected: "mongodb://localhost:27017",
		},
		{
			name:     "variable assignment prefix MONGODB_URI=",
			input:    "MONGODB_URI=mongodb+srv://user:pass@cluster.mongodb.net/db",
			expected: "mongodb+srv://user:pass@cluster.mongodb.net/db",
		},
		{
			name:     "quoted variable assignment prefix",
			input:    `MONGODB_URI="mongodb+srv://user:pass@cluster.mongodb.net/db"`,
			expected: "mongodb+srv://user:pass@cluster.mongodb.net/db",
		},
		{
			name:     "variable assignment prefix MONGO_URI=",
			input:    "MONGO_URI=mongodb://localhost:27017/spatialwatch",
			expected: "mongodb://localhost:27017/spatialwatch",
		},
		{
			name:     "missing colon typo",
			input:    "mongodb+srv//cluster.mongodb.net/db",
			expected: "mongodb+srv://cluster.mongodb.net/db",
		},
		{
			name:     "spaces and newlines",
			input:    "  \n mongodb+srv://user:pass@cluster.mongodb.net/db \r\n ",
			expected: "mongodb+srv://user:pass@cluster.mongodb.net/db",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CleanMongoURI(tt.input)
			if got != tt.expected {
				t.Errorf("CleanMongoURI(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestMaskMongoURI(t *testing.T) {
	input := "mongodb+srv://aeemars:SuperSecretPass123!@cluster0.abcde.mongodb.net/spatialwatch"
	masked := MaskMongoURI(input)

	if masked == input {
		t.Errorf("Password was not masked: %s", masked)
	}
	if masked != "mongodb+srv://aeemars:******@cluster0.abcde.mongodb.net/spatialwatch" {
		t.Errorf("Unexpected masked URI: %s", masked)
	}
}

func TestExtractDatabaseFromURI(t *testing.T) {
	tests := []struct {
		uri      string
		expected string
	}{
		{
			uri:      "mongodb+srv://user:pass@cluster.mongodb.net/spatialwatch?retryWrites=true&w=majority",
			expected: "spatialwatch",
		},
		{
			uri:      "mongodb://localhost:27017/customdb",
			expected: "customdb",
		},
		{
			uri:      "mongodb+srv://user:pass@cluster.mongodb.net/?retryWrites=true",
			expected: "",
		},
		{
			uri:      "mongodb://localhost:27017/",
			expected: "",
		},
		{
			uri:      "mongodb://localhost:27017",
			expected: "",
		},
	}

	for _, tt := range tests {
		got := ExtractDatabaseFromURI(tt.uri)
		if got != tt.expected {
			t.Errorf("ExtractDatabaseFromURI(%q) = %q, want %q", tt.uri, got, tt.expected)
		}
	}
}

func TestIsValidMongoURI(t *testing.T) {
	if !IsValidMongoURI("mongodb+srv://user:pass@cluster.mongodb.net/db") {
		t.Error("Expected mongodb+srv:// to be valid")
	}
	if !IsValidMongoURI("mongodb://localhost:27017") {
		t.Error("Expected mongodb:// to be valid")
	}
	if IsValidMongoURI("beth") {
		t.Error("Expected 'beth' to be invalid")
	}
	if IsValidMongoURI("") {
		t.Error("Expected empty string to be invalid")
	}
}

func TestLoad_RenderExternalURLFallback(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "")
	t.Setenv("RENDER_EXTERNAL_URL", "https://spatial-watch-backend.onrender.com")
	t.Setenv("COOKIE_SAMESITE", "")
	t.Setenv("COOKIE_SECURE", "")

	cfg := Load()
	if cfg.PublicBaseURL != "https://spatial-watch-backend.onrender.com" {
		t.Errorf("PublicBaseURL = %q, want Render external URL", cfg.PublicBaseURL)
	}
	if cfg.CookieSameSite != "none" {
		t.Errorf("CookieSameSite = %q, want %q", cfg.CookieSameSite, "none")
	}
	if !cfg.CookieSecure {
		t.Error("Expected CookieSecure to be true for HTTPS RENDER_EXTERNAL_URL")
	}
}

func TestLoad_ExplicitPublicBaseURLWinsOverRender(t *testing.T) {
	t.Setenv("PUBLIC_BASE_URL", "https://api.example.com")
	t.Setenv("RENDER_EXTERNAL_URL", "https://spatial-watch-backend.onrender.com")
	t.Setenv("COOKIE_SAMESITE", "")
	t.Setenv("COOKIE_SECURE", "")

	cfg := Load()
	if cfg.PublicBaseURL != "https://api.example.com" {
		t.Errorf("PublicBaseURL = %q, want explicit PUBLIC_BASE_URL", cfg.PublicBaseURL)
	}
}

