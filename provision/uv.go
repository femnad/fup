package provision

import (
	"bufio"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"github.com/femnad/fup/common"
	"github.com/femnad/fup/entity"
	"github.com/femnad/fup/internal"
	"github.com/femnad/mare/cmd"
)

var (
	pythonExecutable = regexp.MustCompile(`python(3\.[0-9]+)$`)
)

func getToolVersion(tool string) (string, error) {
	out, err := cmd.Run(cmd.Input{Command: "uv tool list"})
	if err != nil {
		return "", err
	}

	scanner := bufio.NewScanner(strings.NewReader(out.Stdout))
	for scanner.Scan() {
		line := scanner.Text()
		toolVersion := strings.Split(line, " ")
		if len(toolVersion) != 2 {
			return "", fmt.Errorf("unable to determine installed version for %s", tool)
		}
		installedTool := toolVersion[0]
		installedVersion := toolVersion[1]

		if installedTool != tool {
			continue
		}

		return installedVersion, nil
	}

	return "", fmt.Errorf("unable to determine installed version for %s", tool)
}

func installTool(tool entity.UvTool) error {
	version := tool.Version
	if version == "" {
		version = defaultVersion
	}
	name := tool.Name

	pythonVersion := tool.PythonVersion
	if pythonVersion != "" {
		pythonVersion = fmt.Sprintf("--python %s ", pythonVersion)
	}

	_, err := common.Which(name)
	if err == nil {
		if version == defaultVersion {
			return nil
		}

		var installedVersion string
		installedVersion, err = getToolVersion(name)
		if err != nil {
			return err
		}

		if installedVersion == version {
			return nil
		}
	}

	internal.Logger.Debug().Str("tool", name).Str("version", version).Msg("Installing uv tool")
	return cmd.RunErrOnly(cmd.Input{Command: fmt.Sprintf("uv tool install %s%s@%s", pythonVersion, name, version)})
}

func getInstalledUvPython() (*map[string]bool, error) {
	installed := make(map[string]bool)

	uvCmd := exec.Command("uv", "python", "list")
	stdout, err := uvCmd.StdoutPipe()
	if err != nil {
		return nil, err
	}

	err = uvCmd.Start()
	if err != nil {
		return nil, err
	}

	scanner := bufio.NewScanner(stdout)
	for scanner.Scan() {
		line := scanner.Text()
		fields := strings.Fields(line)

		exe := fields[len(fields)-1]
		foundExe := pythonExecutable.FindStringSubmatch(exe)
		if foundExe == nil {
			continue
		}

		if len(foundExe) == 2 {
			installed[foundExe[1]] = true
		}
	}
	err = scanner.Err()
	if err != nil {
		return nil, err
	}

	err = uvCmd.Wait()
	if err != nil {
		return nil, err
	}

	return &installed, nil
}

func uvInstallTools(cfg entity.Config) error {
	var errs []error
	var err error
	var haveVersions *map[string]bool

	for _, tool := range cfg.UvTools {
		needsPython := tool.PythonVersion
		if needsPython != "" {
			if haveVersions == nil {
				haveVersions, err = getInstalledUvPython()
				if err != nil {
					return err
				}
			}

			installed, known := (*haveVersions)[needsPython]
			if !known || !installed {
				internal.Logger.Debug().Str("version", needsPython).Msg("Installing uv python")
				in := cmd.Input{Command: fmt.Sprintf("uv python install %s", needsPython)}
				_, err = cmd.RunFmtErr(in)
				if err != nil {
					return err
				}
			}
		}

		err = installTool(tool)
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}
