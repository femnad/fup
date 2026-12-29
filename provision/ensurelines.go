package provision

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"path"
	"regexp"
	"strings"

	mapset "github.com/deckarep/golang-set/v2"

	"github.com/femnad/fup/common"
	"github.com/femnad/fup/entity"
	"github.com/femnad/fup/internal"
	"github.com/femnad/fup/precheck/when"
)

var (
	ensureFns = map[string]func(string, *os.File, entity.LineInFile) (ensureResult, error){
		"ensure":  ensure,
		"replace": replace,
	}
)

type ensureResult struct {
	changed bool
	new     bool
}

func ensure(file string, tmpFile *os.File, line entity.LineInFile) (result ensureResult, err error) {
	newLines := mapset.NewSet[string]()
	for _, l := range line.Lines {
		newLines.Add(l)
	}

	var newFile bool
	srcFile, err := os.Open(file)
	if os.IsNotExist(err) {
		newFile = true
	} else if err != nil {
		return
	}
	defer srcFile.Close()

	contentMatchProgress := false
	contentPresent := false
	contentLines := strings.Split(line.Content, "\n")
	numContentLines := len(contentLines)

	if !newFile {
		scanner := bufio.NewScanner(srcFile)
		var contentIdx int
		var current string

		var lineIdx int
		for scanner.Scan() {
			current = scanner.Text()

			checkContent := !contentPresent
			if contentMatchProgress || lineIdx == 0 {
				checkContent = true
			}
			if checkContent {
				if contentIdx < numContentLines && contentLines[contentIdx] == current {
					contentMatchProgress = true
					if contentIdx == numContentLines-1 {
						contentPresent = true
					}
					contentIdx++
				} else {
					contentMatchProgress = false
					contentIdx = 0
				}
			}

			if newLines.Contains(current) {
				newLines.Remove(current)
			}
			lineIdx++

			_, err = fmt.Fprintf(tmpFile, "%s\n", current)
			if err != nil {
				return result, err
			}
		}

		err = scanner.Err()
		if err != nil {
			return result, err
		}

	}

	if newLines.Cardinality() == 0 && contentPresent {
		return
	}

	newLines.Each(func(l string) bool {
		_, err = fmt.Fprintf(tmpFile, "%s\n", l)
		return err != nil
	})
	if newLines.Cardinality() > 0 && err != nil {
		return result, fmt.Errorf("error ensuring lines in file %s: %s", file, err)
	}

	if !contentPresent {
		for _, l := range contentLines {
			_, err = fmt.Fprintf(tmpFile, "%s\n", l)
			if err != nil {
				return result, fmt.Errorf("error ensuring content in file %s", file)
			}
		}
	}

	return ensureResult{changed: true, new: newFile}, nil
}

func replace(file string, tmpFile *os.File, line entity.LineInFile) (result ensureResult, err error) {
	srcFile, err := os.Open(file)
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	} else if err != nil {
		return
	}
	defer srcFile.Close()

	scanner := bufio.NewScanner(srcFile)
	scanner.Split(bufio.ScanLines)

	replacements := make(map[string]entity.Replacement)
	for _, replacement := range line.Replace {
		replacements[replacement.Old] = replacement
	}

	var changed bool
	for scanner.Scan() {
		var absent bool
		var found bool
		var oldLine string
		var newLine string
		l := scanner.Text()

		for _, needle := range replacements {
			var regex *regexp.Regexp
			absent = needle.Absent
			oldLine = needle.Old
			newLine = needle.New

			if needle.Regex {
				if l == newLine {
					found = true
					break
				}

				regex, err = regexp.Compile(oldLine)
				if err != nil {
					return result, err
				}

				if regex.MatchString(l) {
					changed = true
					found = true
					l = newLine
					break
				}
			} else if l == oldLine {
				changed = true
				found = true
				l = newLine
				break
			}
		}

		if found {
			delete(replacements, oldLine)
		}

		if absent && changed {
			continue
		}

		_, err = tmpFile.WriteString(l + "\n")
		if err != nil {
			return
		}
	}

	err = scanner.Err()
	if err != nil {
		return result, err
	}

	for _, replacement := range replacements {
		if replacement.Absent || !replacement.Ensure {
			continue
		}

		_, err = tmpFile.WriteString(replacement.New + "\n")
		if err != nil {
			return
		}
		changed = true
	}

	return ensureResult{changed: changed}, nil
}

func ensureLine(config entity.Config, line entity.LineInFile) error {
	target := internal.ExpandUser(line.File)
	if !when.ShouldRun(line) {
		whenText := internal.PrettyLogStr(line.When)
		internal.Logger.Trace().Str("target", target).Str("when", whenText).Str("file", line.File).Msg(
			"Skipping line")
		return nil
	}

	tmpFile, err := os.CreateTemp(tmpDir, "fup")
	if err != nil {
		return err
	}

	ensureFn, ok := ensureFns[line.Name]
	if !ok {
		return fmt.Errorf("no method for %s'ing a line", line.Name)
	}

	result, err := ensureFn(target, tmpFile, line)
	if err != nil {
		return err
	}

	tmpPath := tmpFile.Name()
	if !result.changed {
		internal.Logger.Trace().Str("target", target).Msg("Not modifying file as no changes were found")
		err = os.Remove(tmpPath)
		if err != nil {
			return err
		}
		return nil
	}

	targetDir, _ := path.Split(target)
	err = ensureDirExist(targetDir)
	if err != nil {
		return err
	}

	err = internal.Move(tmpPath, target, result.new, 0)
	if err != nil {
		return fmt.Errorf("error renaming %s to %s: %v", tmpPath, target, err)
	}

	for _, runStep := range line.RunAfter {
		name := runStep.Name()
		internal.Logger.Trace().Str("step", name).Str("target", target).Msg(
			"Executing cmd for step")
		err = runStep.Run(config)
		if err != nil {
			return err
		}
	}

	restoreCon, err := common.Which("restorecon")
	if !line.RestoreCon && err == nil {
		cmds := []string{fmt.Sprintf("%s %%s", restoreCon), "chmod 0644 %s", "chown root:root %s"}
		for _, cmd := range cmds {
			cmd = fmt.Sprintf(cmd, target)
			err = internal.MaybeRunWithSudo(cmd)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

func ensureLines(config entity.Config) error {
	for _, line := range config.EnsureLines {
		err := ensureLine(config, line)
		if err != nil {
			internal.Logger.Error().Err(err).Str("file", line.File).Msg("Error ensuring line in file")
			return err
		}
	}

	return nil
}
