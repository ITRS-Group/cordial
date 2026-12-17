package geneos

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"slices"
	"sync"
	"time"
)

// Initialise templates for the given component on the specified host.
// If ct is nil then all component templates will be initialised.
//
// Unless override is true, an existing template is only replaced if it
// is an unmodified earlier default, see UpgradeTemplates.
func WriteTemplates(h *Host, ct *Component, override bool) (err error) {
	for ct := range ct.OrList() {
		if len(ct.Templates) == 0 {
			continue
		}
		templateDir := h.PathTo(ct, "templates")
		h.MkdirAll(templateDir, 0775)

		for _, t := range ct.Templates {
			tmpl := t.Content

			output := h.Join(templateDir, t.Filename)
			if _, err := h.Stat(output); err == nil && !override {
				if err = upgradeTemplate(h, ct, output, t); err != nil {
					return err
				}
				continue
			}
			if err = h.WriteFile(output, tmpl, 0664); err != nil {
				return
			}
			fmt.Printf("%s template %q written to %s\n", ct, t.Filename, templateDir)
		}
	}

	return
}

// UpgradeTemplates replaces each template of component ct on host h
// that is an unmodified earlier default with the current default. A
// template is an earlier default if its checksum is one of those of the
// shipped versions in shippedTemplates. A template that has been
// changed is left alone. The replaced template is kept with a
// timestamped `.old` suffix. If ct is nil then the templates of all
// components are checked.
func UpgradeTemplates(h *Host, ct *Component) (err error) {
	for ct := range ct.OrList() {
		if len(ct.Templates) == 0 {
			continue
		}
		templateDir := h.PathTo(ct, "templates")
		for _, t := range ct.Templates {
			err = errors.Join(err, upgradeTemplate(h, ct, h.Join(templateDir, t.Filename), t))
		}
	}
	return
}

var templateUpgradeLocks sync.Map

func checksum(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

// upgradeTemplate replaces the template file at path with the current
// default t if it is an unmodified earlier default.
func upgradeTemplate(h *Host, ct *Component, path string, t Templates) error {
	shipped := shippedTemplates[t.Filename]
	if len(shipped) == 0 {
		return nil
	}

	// instances of a type can be rebuilt in parallel
	mutex, _ := templateUpgradeLocks.LoadOrStore(h.String()+":"+path, &sync.Mutex{})
	lock := mutex.(*sync.Mutex)
	lock.Lock()
	defer lock.Unlock()

	data, err := h.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	sum := checksum(data)
	if sum == checksum(t.Content) || !slices.Contains(shipped, sum) {
		return nil
	}

	backup := path + "." + time.Now().UTC().Format("20060102150405") + ".old"
	if err = h.WriteFile(backup, data, 0664); err != nil {
		return fmt.Errorf("keep earlier template %s: %w", path, err)
	}
	staged := path + ".new"
	if err = h.WriteFile(staged, t.Content, 0664); err != nil {
		return fmt.Errorf("update template %s: %w", path, err)
	}
	if err = h.Rename(staged, path); err != nil {
		_ = h.Remove(staged)
		return fmt.Errorf("update template %s: %w", path, err)
	}
	log.Debug("template upgraded", slog.String("path", path), slog.String("from", sum))
	fmt.Printf("%s template %q on %s was an earlier default and has been updated, the earlier version is kept as %s\n", ct, t.Filename, h, h.Base(backup))
	return nil
}

// IsShippedTemplate returns true if content is a shipped version of the
// default template filename, including the current one.
func IsShippedTemplate(filename string, content []byte) bool {
	return slices.Contains(shippedTemplates[filename], checksum(content))
}
