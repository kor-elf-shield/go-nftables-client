package batch

import (
	"strings"

	"git.kor-elf.net/kor-elf-shield/go-nftables-client/contract"
	"git.kor-elf.net/kor-elf-shield/go-nftables-client/internal/pkg"
)

type commandRun struct {
	file *pkg.File
}

func NewCommand(file *pkg.File) contract.CommandRun {
	return &commandRun{
		file: file,
	}
}

func (c *commandRun) Run(args ...string) error {
	_, err := c.file.Write([]byte(strings.Join(args, " ")))
	return err
}
