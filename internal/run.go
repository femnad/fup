package internal

import (
	"fmt"
	"io"
	"os"
	"path"

	marecmd "github.com/femnad/mare/cmd"
)

func MaybeWarnPasswordRequired(cmdStr string) {
	out, _ := marecmd.Run(marecmd.Input{Command: "sudo -Nnv"})
	if out.Code == 0 {
		return
	}

	Logger.Warn().Str("cmd", cmdStr).Msg("Sudo authentication required for escalating privileges")
}

func needsSudoForPath(dst string) (bool, error) {
	isRoot, err := IsUserRoot()
	if err != nil {
		return false, err
	}

	var sudo bool
	if isRoot {
		sudo = false
	} else {
		sudo = !IsHomePath(dst)
	}

	return sudo, nil
}

func MaybeRunWithSudo(cmdStr string) error {
	isRoot, err := IsUserRoot()
	if err != nil {
		return err
	}

	if !isRoot {
		MaybeWarnPasswordRequired(cmdStr)
	}

	cmd := marecmd.Input{Command: cmdStr, Sudo: !isRoot}
	err = marecmd.RunErrOnly(cmd)
	return err
}

func MaybeRunWithSudoForPath(cmdStr, targetPath string) error {
	if !path.IsAbs(targetPath) {
		wd, err := os.Getwd()
		if err != nil {
			return err
		}
		targetPath = path.Join(wd, targetPath)
	}

	needsSudo, err := needsSudoForPath(targetPath)
	if err != nil {
		return err
	}

	if needsSudo {
		MaybeWarnPasswordRequired(cmdStr)
	}

	cmd := marecmd.Input{Command: cmdStr, Sudo: needsSudo}
	err = marecmd.RunErrOnly(cmd)
	return err
}

func move(src, dst string) error {
	dstParent := path.Dir(dst)
	err := EnsureDirExists(dstParent)
	if err != nil {
		return err
	}

	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()

	info, err := in.Stat()
	if err != nil {
		return err
	}

	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, info.Mode().Perm())
	if err != nil {
		return err
	}
	defer out.Close()

	_, err = io.Copy(out, in)
	if err != nil {
		return err
	}

	return os.Remove(src)
}

func Move(src, dst string, setOwner bool, mode int) error {
	if IsHomePath(dst) {
		return move(src, dst)
	}

	mv := fmt.Sprintf("mv %s %s", src, dst)
	err := MaybeRunWithSudoForPath(mv, dst)
	if err != nil {
		return err
	}

	if !setOwner {
		return nil
	}

	err = Chown(dst, rootUser, rootUser)
	if err != nil {
		return err
	}

	if mode == 0 {
		return Chmod(dst, defaultFileMode)
	}

	return Chmod(dst, mode)
}
