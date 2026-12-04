package goxmlview

import "testing"

func TestDefaultConfig(t *testing.T) {
	c := DefaultConfig()
	if c.MaxDocumentSize != 1<<20 {
		t.Errorf("MaxDocumentSize = %d, want %d", c.MaxDocumentSize, 1<<20)
	}
	if c.MaxNestingDepth != 32 {
		t.Errorf("MaxNestingDepth = %d, want 32", c.MaxNestingDepth)
	}
	if c.MaxAttributesPerElement != 32 {
		t.Errorf("MaxAttributesPerElement = %d, want 32", c.MaxAttributesPerElement)
	}
	if c.MaxExpressionLength != 1024 {
		t.Errorf("MaxExpressionLength = %d, want 1024", c.MaxExpressionLength)
	}
	if err := c.validate(); err != nil {
		t.Fatalf("DefaultConfig failed validate: %v", err)
	}
}

func TestConfigValidate(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*Config)
	}{
		{"zero document size", func(c *Config) { c.MaxDocumentSize = 0 }},
		{"negative document size", func(c *Config) { c.MaxDocumentSize = -1 }},
		{"huge document size", func(c *Config) { c.MaxDocumentSize = 1 << 30 }},
		{"zero depth", func(c *Config) { c.MaxNestingDepth = 0 }},
		{"zero attributes", func(c *Config) { c.MaxAttributesPerElement = 0 }},
		{"negative expression length", func(c *Config) { c.MaxExpressionLength = -8 }},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			c := DefaultConfig() // fresh copy per case: mutations must not leak
			tc.mutate(&c)
			if err := c.validate(); err == nil {
				t.Error("expected error, got nil")
			}
		})
	}
}
