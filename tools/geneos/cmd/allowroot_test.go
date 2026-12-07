package cmd

import (
	"testing"

	"github.com/spf13/cobra"

	"github.com/itrs-group/cordial/pkg/config"
)

func TestRootAllowed(t *testing.T) {
	previousFlag := AllowRoot
	previousConfig := config.Get[bool](config.Global(), "allow-root")
	t.Cleanup(func() {
		AllowRoot = previousFlag
		config.Set(config.Global(), "allow-root", previousConfig)
	})

	plain := &cobra.Command{Use: "start"}
	annotated := &cobra.Command{Use: "ls", Annotations: map[string]string{CmdAllowRoot: "true"}}
	help := &cobra.Command{Use: "help"}

	tests := []struct {
		name   string
		flag   bool
		config bool
		cmd    *cobra.Command
		want   bool
	}{
		{"nothing set", false, false, plain, false},
		{"flag", true, false, plain, true},
		{"global config", false, true, plain, true},
		{"annotation", false, false, annotated, true},
		{"help", false, false, help, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			AllowRoot = tt.flag
			config.Set(config.Global(), "allow-root", tt.config)
			if got := rootAllowed(tt.cmd); got != tt.want {
				t.Errorf("rootAllowed() = %v, want %v", got, tt.want)
			}
		})
	}
}

// `geneos config set allow-root=true` stores the value as a string
func TestRootAllowedStringValue(t *testing.T) {
	previousFlag := AllowRoot
	previousConfig := config.Get[bool](config.Global(), "allow-root")
	t.Cleanup(func() {
		AllowRoot = previousFlag
		config.Set(config.Global(), "allow-root", previousConfig)
	})
	AllowRoot = false
	command := &cobra.Command{Use: "start"}
	for value, want := range map[string]bool{"true": true, "false": false, "": false} {
		config.Set(config.Global(), "allow-root", value)
		if got := rootAllowed(command); got != want {
			t.Errorf("allow-root=%q: rootAllowed() = %v, want %v", value, got, want)
		}
	}
}
