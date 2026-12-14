// 从项目根目录运行 go run ./scripts/newproject <module> <target>。
package main

import (
	"bytes"
	_ "embed"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"golang.org/x/mod/modfile"
	"golang.org/x/mod/module"
)

// 只分发模板文件，不递归复制工作区，避免带出 .env、本地配置、日志等。
//
//go:embed files.txt
var manifest string

var files = strings.Fields(manifest)

const emptyRegistry = `package router

import (
	"github.com/cloudwego/hertz/pkg/route"

	"{{module}}/internal/infrastructure"
	// module imports
)

func registerModules(v1 *route.RouterGroup, resources infrastructure.Resources) {
	// module routes
}
`

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "用法: go run ./scripts/newproject <Go 模块路径> <目标目录>")
		os.Exit(2)
	}
	if err := generate(os.Args[1], os.Args[2]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("已创建 %s，进入 %s 后运行 go test ./... 和 go run .\n", os.Args[1], os.Args[2])
}

func generate(name, dest string) error {
	if err := module.CheckImportPath(name); err != nil {
		return err
	}
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return fmt.Errorf("请在模板根目录运行: %w", err)
	}
	old := modfile.ModulePath(data)
	if old == "" || old == name {
		return fmt.Errorf("请使用新的模块路径，当前模块为 %q", old)
	}
	// 先读完所有文件，再创建目标目录。Mkdir 拒绝覆盖已有目录。
	sources := make(map[string][]byte, len(files))
	for _, path := range files {
		if !filepath.IsLocal(path) || path == ".env" || (strings.HasPrefix(path, ".env.") && path != ".env.example") {
			return fmt.Errorf("无效的模板路径 %q", path)
		}
		info, err := os.Lstat(path)
		if err != nil {
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("模板文件类型异常: %s", path)
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		switch {
		case path == "internal/router/modules.go":
			// 新项目从空注册表开始，避免引用当前项目已添加的模块。
			b = []byte(strings.ReplaceAll(emptyRegistry, "{{module}}", name))
		case path == "Makefile":
			b = bytes.TrimSpace(bytes.TrimSuffix(b, []byte("include scripts/newproject/smoke.mk\n")))
			b = append(b, '\n')
		case path == "go.mod":
			b = bytes.Replace(b, []byte("module "+old), []byte("module "+name), 1)
		case strings.HasSuffix(path, ".go"):
			b = bytes.ReplaceAll(b, []byte(`"`+old+"/"), []byte(`"`+name+"/"))
		case path == "README.md" || path == "README.en.md":
			_, content, _ := bytes.Cut(b, []byte("\n"))
			header, starter, startOK := bytes.Cut(content, []byte("<!-- starter -->\n"))
			_, body, endOK := bytes.Cut(starter, []byte("<!-- application -->\n"))
			if !startOK || !endOK {
				return fmt.Errorf("%s 缺少模板说明分隔标记", path)
			}
			b = append([]byte("# "+name+"\n"), bytes.TrimRight(header, "\n")...)
			b = append(b, '\n')
			b = append(b, body...)
		}
		sources[path] = b
	}
	if err := os.Mkdir(dest, 0755); err != nil {
		return err
	}
	complete := false
	defer func() {
		if !complete {
			os.RemoveAll(dest)
		}
	}()
	for _, path := range files {
		target := filepath.Join(dest, path)
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(target, sources[path], 0644); err != nil {
			return err
		}
	}
	complete = true
	return nil
}
