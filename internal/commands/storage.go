package commands

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// Command represents a stored command with its metadata
type Command struct {
	Alias       string `json:"alias"`
	Command     string `json:"command"`
	Group       string `json:"group"`
	Description string `json:"description"`
}

// CommandStore manages the storage of commands
type CommandStore struct {
	Commands []Command `json:"commands"`
	filePath string
}

// NewCommandStore creates a new CommandStore instance
func NewCommandStore() (*CommandStore, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, fmt.Errorf("error getting home directory: %v", err)
	}

	filePath := filepath.Join(home, ".ag", "commands.json")
	store := &CommandStore{
		filePath: filePath,
	}

	if err := store.load(); err != nil {
		return nil, err
	}

	return store, nil
}

// load reads commands from the JSON file
func (s *CommandStore) load() error {
	data, err := os.ReadFile(s.filePath)
	if err != nil {
		if os.IsNotExist(err) {
			s.Commands = []Command{}
			return nil
		}
		return fmt.Errorf("error reading commands file: %v", err)
	}

	if err := json.Unmarshal(data, &s.Commands); err != nil {
		return fmt.Errorf("error parsing commands file: %v", err)
	}

	return nil
}

// save writes commands to the JSON file
func (s *CommandStore) save() error {
	data, err := json.MarshalIndent(s.Commands, "", "  ")
	if err != nil {
		return fmt.Errorf("error marshaling commands: %v", err)
	}

	if err := os.WriteFile(s.filePath, data, 0644); err != nil {
		return fmt.Errorf("error writing commands file: %v", err)
	}

	return nil
}

// Add adds a new command or updates an existing one
func (s *CommandStore) Add(cmd Command) error {
	for i, existing := range s.Commands {
		if existing.Alias == cmd.Alias {
			s.Commands[i] = cmd
			return s.save()
		}
	}

	s.Commands = append(s.Commands, cmd)
	return s.save()
}

// Remove deletes a command by its alias
func (s *CommandStore) Remove(alias string) error {
	for i, cmd := range s.Commands {
		if cmd.Alias == alias {
			s.Commands = append(s.Commands[:i], s.Commands[i+1:]...)
			return s.save()
		}
	}
	return fmt.Errorf("command with alias '%s' not found", alias)
}

// Get retrieves a command by its alias
func (s *CommandStore) Get(alias string) (*Command, error) {
	for _, cmd := range s.Commands {
		if cmd.Alias == alias {
			return &cmd, nil
		}
	}
	return nil, fmt.Errorf("command with alias '%s' not found", alias)
}

// List returns all commands, optionally filtered by group
func (s *CommandStore) List(group string) []Command {
	if group == "" {
		return s.Commands
	}

	var filtered []Command
	for _, cmd := range s.Commands {
		if cmd.Group == group {
			filtered = append(filtered, cmd)
		}
	}
	return filtered
}

// Search finds commands matching the given term
func (s *CommandStore) Search(term string) []Command {
	var results []Command
	for _, cmd := range s.Commands {
		if contains(cmd.Alias, term) || contains(cmd.Command, term) || contains(cmd.Description, term) {
			results = append(results, cmd)
		}
	}
	return results
}

// contains checks if a string contains another string
func contains(s, substr string) bool {
	return len(s) >= len(substr) && s[:len(substr)] == substr
} 