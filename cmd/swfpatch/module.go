// Builds the reloadable panel module. Each build gets a new file name and
// version.txt names the current one, which the running add-on polls.
package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

const moduleDir = "frontend/s/sv/auto"

func buildModule(flexHome, javaHome string) error {
	if err := os.MkdirAll(moduleDir, 0o755); err != nil {
		return err
	}
	old, err := filepath.Glob(filepath.Join(moduleDir, "panel-*.swf"))
	if err != nil {
		return err
	}
	name := fmt.Sprintf("panel-%d.swf", time.Now().Unix())
	if err := compile(flexHome, javaHome, "panel/Panel.as", filepath.Join(moduleDir, name)); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(moduleDir, "version.txt"), []byte(name), 0o644); err != nil {
		return err
	}
	for _, path := range old {
		if err := os.Remove(path); err != nil {
			return err
		}
	}
	fmt.Println("module", name)
	return nil
}
