package support

import (
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// ListProfileDirectories：列出 profilesRoot 下的直接 profile 目录名。
// 跳过隐藏目录（含 .<name>.staging-* 临时目录）、node_modules、
// 含路径分隔符/空字节的脏名以及普通文件；符号链接先 Stat 判断是否目录。
// 目录不存在或没有可用目录时返回空列表；其它读取错误返回 error，由调用方
// 决定展示口径。结果按名称排序。
func ListProfileDirectories(profilesRoot string) ([]string, error) {
	entries, err := os.ReadDir(profilesRoot)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, err
	}
	profiles := make([]string, 0, len(entries))
	for _, entry := range entries {
		name := entry.Name()
		if name == "" || name == "." || name == ".." || name == "node_modules" ||
			strings.HasPrefix(name, ".") || strings.ContainsAny(name, `/\`) || strings.ContainsRune(name, '\x00') {
			continue
		}
		isDir := entry.IsDir()
		if !isDir && entry.Type()&os.ModeSymlink != 0 {
			if info, statErr := os.Stat(filepath.Join(profilesRoot, name)); statErr == nil {
				isDir = info.IsDir()
			}
		}
		if !isDir {
			continue
		}
		profiles = append(profiles, name)
	}
	if len(profiles) == 0 {
		return []string{}, nil
	}
	sort.Strings(profiles)
	return profiles, nil
}
