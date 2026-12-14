// Run from the application root: go run ./scripts/newmodule order
package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"go/format"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"text/template"

	"golang.org/x/mod/modfile"
)

//go:embed templates/*.tmpl
var sources embed.FS

const registry = "internal/router/modules.go"

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "用法: go run ./scripts/newmodule order")
		os.Exit(2)
	}
	if err := generate(os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("已注册 POST /api/v1/%s/detail\n", os.Args[1])
}

func generate(name string) error {
	if !regexp.MustCompile("^[a-z][a-z0-9_]{0,47}$").MatchString(name) || token.Lookup(name).IsKeyword() || name == "internal" || name == "vendor" || name == "main" || name == "testdata" {
		return errors.New("请使用小写字母开头的非保留 Go 包名，最长 48 个字符")
	}
	data, err := os.ReadFile("go.mod")
	if err != nil {
		return err
	}
	path := modfile.ModulePath(data)
	if path == "" {
		return errors.New("invalid go.mod")
	}
	// 防止两个生成操作同时更新注册表。
	lock, err := os.OpenFile(registry+".lock", os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	lock.Close()
	defer os.Remove(lock.Name())
	src, err := os.ReadFile(registry)
	if err != nil {
		return err
	}
	routes := string(src)
	modulePath := path + "/internal/module/" + name
	importPath := modulePath + "/router"
	if strings.Contains(routes, `"`+importPath+`"`) {
		return errors.New("模块已注册")
	}
	for marker, line := range map[string]string{
		"// module imports": fmt.Sprintf("%srouter %q\n%sservice %q", name, importPath, name, modulePath+"/service"),
		"// module routes":  fmt.Sprintf("%srouter.RegisterRoutes(v1, %sservice.New())", name, name),
	} {
		if strings.Count(routes, marker) != 1 {
			return fmt.Errorf("缺少或重复注册标记 %q", marker)
		}
		routes = strings.Replace(routes, marker, line+"\n"+marker, 1)
	}
	updated, err := format.Source([]byte(routes))
	if err != nil {
		return err
	}
	moduleDir := "internal/module/" + name
	dtoDir := "internal/data/dto/" + name
	// 只回滚本次创建的目录，已有模块与 DTO 保持原样。
	committed := false
	for _, dir := range []string{moduleDir, dtoDir} {
		if err := os.MkdirAll(filepath.Dir(dir), 0755); err != nil {
			return err
		}
		if err := os.Mkdir(dir, 0755); err != nil {
			return err
		}
		defer func() {
			if !committed {
				os.RemoveAll(dir)
			}
		}()
	}
	templates, err := template.ParseFS(sources, "templates/*.tmpl")
	if err != nil {
		return err
	}
	for file, target := range map[string]string{
		"dto.tmpl":     dtoDir + "/detail.go",
		"router.tmpl":  moduleDir + "/router/router.go",
		"handler.tmpl": moduleDir + "/handler/detail.go",
		"service.tmpl": moduleDir + "/service/service.go",
		"detail.tmpl":  moduleDir + "/service/" + name + "_detail.go",
		"test.tmpl":    moduleDir + "/router/router_test.go",
	} {
		var buf bytes.Buffer
		if err := templates.ExecuteTemplate(&buf, file, struct{ Module, Name string }{path, name}); err != nil {
			return err
		}
		code, err := format.Source(buf.Bytes())
		if err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(target, code, 0644); err != nil {
			return err
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(registry), ".modules-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(updated)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err := os.Chmod(tmp.Name(), 0644); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), registry); err != nil {
		return err
	}
	committed = true
	return nil
}
