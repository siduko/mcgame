// Compiles the add-on class with the Flex SDK. GameLoader is only a stub at
// compile time and is left out of the output, so the class from the game SWF is
// the one extended at run time.
package main

import (
	"os"
	"os/exec"
	"path/filepath"
)

func compile(flexHome, javaHome, entry, out string) error {
	source, err := filepath.Abs("client-addon")
	if err != nil {
		return err
	}
	output, err := filepath.Abs(out)
	if err != nil {
		return err
	}
	frameworks := filepath.Join(flexHome, "frameworks")
	cmd := exec.Command(filepath.Join(javaHome, "bin", "java"),
		"-jar", filepath.Join(flexHome, "lib", "mxmlc.jar"),
		"+flexlib="+frameworks,
		"+playerglobalHome="+filepath.Join(frameworks, "libs", "player"),
		"-target-player=30.0",
		"-static-link-runtime-shared-libraries=true",
		"-source-path+="+filepath.Join(source, "stub"),
		"-externs=GameLoader",
		"-omit-trace-statements=false",
		"-output="+output,
		filepath.Join(source, "src", filepath.FromSlash(entry)),
	)
	cmd.Env = append(os.Environ(), "PLAYERGLOBAL_HOME="+filepath.Join(frameworks, "libs", "player"))
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

func defaultDir(env string, parts ...string) string {
	if dir := os.Getenv(env); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(append([]string{home}, parts...)...)
}
