package replication

import (
	"fmt"
	"strings"
)

type Info struct {
	Role   Role
	ID     string
	Offset int64
}

func (i Info) String() string {
	return strings.Join([]string{
		"# Replication",
		fmt.Sprintf("role:%s", i.Role),
		fmt.Sprintf("master_replid:%s", i.ID),
		fmt.Sprintf("master_repl_offset:%d", i.Offset),
		"",
	}, "\n")
}
