// kit-design-md: 把仓库里 134 份 DESIGN.md 嵌进二进制，按需抽出，省去来回拷贝。
//
// 用法:
//   kit-design-md list            列出全部站点
//   kit-design-md get <site>...   把 DESIGN.md 打到 stdout（重定向即可落盘）
//   kit-design-md <site>          同 get <site>
package main

import (
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed design-md
var designs embed.FS

func main() {
	args := os.Args[1:]
	switch {
	case len(args) > 0 && (args[0] == "-h" || args[0] == "--help" || args[0] == "help"):
		help()
	case len(args) == 0 || args[0] == "list":
		list()
	case args[0] == "get":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "usage: kit-design-md get <site>...")
			os.Exit(2)
		}
		for _, site := range args[1:] {
			get(site)
		}
	default:
		get(args[0])
	}
}

func help() {
	fmt.Print(`kit-design-md: 134 份 DESIGN.md 内嵌在二进制里，按需抽出。

用法:
  kit-design-md list            列出全部站点
  kit-design-md get <site>...   把 DESIGN.md 打到 stdout（重定向即可落盘）
  kit-design-md <site>          同 get <site>
  kit-design-md -h              显示本帮助

示例:
  kit-design-md list | grep linear
  kit-design-md get apple > DESIGN.md
`)
}

func list() {
	entries, err := fs.ReadDir(designs, "design-md")
	if err != nil {
		die(err)
	}
	for _, e := range entries {
		if e.IsDir() {
			if _, err := fs.Stat(designs, "design-md/"+e.Name()+"/DESIGN.md"); err == nil {
				fmt.Println(e.Name())
			}
		}
	}
}

func get(site string) {
	data, err := fs.ReadFile(designs, filepath.Join("design-md", site, "DESIGN.md"))
	if err != nil {
		die(fmt.Errorf("%s: %w（用 kit-design-md list 查看可用站点）", site, err))
	}
	os.Stdout.Write(data)
}

func die(err error) {
	fmt.Fprintln(os.Stderr, "kit-design-md:", err)
	os.Exit(1)
}
