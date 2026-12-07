package main

// 采集辅助:在 BindService 调用所在的包目录临时生成 fun_gen_helper_test.go
// (测试文件可访问包内类型,天然解决"服务定义在 package main"不可 import 的问题),
// go test 执行完毕后删除。fun 框架本体零改动,只用其公开 API

import (
	"crypto/sha1"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

const helperTestFile = "fun_gen_helper_test.go"
const helperTestName = "TestFunGenHelper"

// helperTarget 一个待生成辅助测试的包目录
type helperTarget struct {
	Dir  string
	Pkg  string
	Refs []serviceRef
}

type helperRef struct {
	Alias    string // 引用别名(&pkg.Svc 的 pkg);同包引用为空
	Import   string // 引用的导入路径
	TypeName string
}

// runFunGen 扫描绑定调用,生成辅助测试并执行:
// lang: "ts" / "go" / "both";out 为 GenCode 输出目录(会被 fun 清空重建)
func runFunGen(moduleRoot, lang, out string) error {
	targets, err := scanBindTargets(moduleRoot)
	if err != nil {
		return err
	}
	if len(targets) == 0 {
		return fmt.Errorf("未在模块中找到 BindService/BindServiceForGen 调用。" +
			"请确认服务注册代码,或用 -from 直接指定元数据 JSON 文件")
	}

	// 清理保险:先移除可能的历史残留
	defer cleanupHelpers(targets)
	cleanupHelpers(targets)

	funPath := funImportPath(moduleRoot)
	pkgs := make([]string, 0, len(targets))
	slugs := make([]string, 0, len(targets))
	for _, t := range targets {
		rel, err := filepath.Rel(moduleRoot, t.Dir)
		if err != nil {
			return err
		}
		// 关键隔离：go test 并行执行各包辅助测试，而 fun.GenCode 开篇会
		// RemoveAll 整个输出目录——共享同一目录必然互相踩踏（并发 rmdir 撞
		// 非空目录 panic，串行则后跑者清空先跑者产物）。每包写入独立子目录，
		// 全部结束后再合并到 out 顶层布局
		slug := pkgSlug(rel)
		if err := writeHelperTest(t, funPath, slug); err != nil {
			return err
		}
		slugs = append(slugs, slug)
		pkg := "./" + filepath.ToSlash(rel)
		pkgs = append(pkgs, pkg)
	}

	args := append([]string{"test", "-vet=off", "-count=1", "-run", "^" + helperTestName + "$"}, pkgs...)
	cmd := exec.Command("go", args...)
	cmd.Dir = moduleRoot
	cmd.Env = append(os.Environ(), "FUN_OUT="+out, "FUN_LANG="+lang)
	cmd.Stdout, cmd.Stderr = os.Stderr, os.Stderr
	if err := cmd.Run(); err != nil {
		cleanupHelpers(targets)
		return fmt.Errorf("采集执行失败: %w", err)
	}
	return mergeGenOutputs(out, slugs)
}

// pkgSlug 为包相对路径生成稳定唯一的输出子目录名
func pkgSlug(rel string) string {
	sum := sha1.Sum([]byte(rel))
	return fmt.Sprintf("p%x", sum[:6])
}

// mergeGenOutputs 把各包独立输出目录的产物合并进 out 顶层布局（out/ts、out/go）。
// 共享运行时文件（client.ts/fun.ts 等）各包内容一致；服务/类型文件按服务名区分，
// 同一服务被多个入口包重复绑定时产物相同，覆盖即去重。合并后删除包级目录
func mergeGenOutputs(out string, slugs []string) error {
	sort.Strings(slugs)
	for _, slug := range slugs {
		base := filepath.Join(out, slug)
		entries, err := os.ReadDir(base)
		if err != nil {
			continue // 该包无产物（如无有效服务绑定），跳过
		}
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			langDir := filepath.Join(base, e.Name())
			files, err := os.ReadDir(langDir)
			if err != nil {
				continue
			}
			dstDir := filepath.Join(out, e.Name())
			if err := os.MkdirAll(dstDir, 0o755); err != nil {
				return err
			}
			for _, f := range files {
				if f.IsDir() {
					continue
				}
				data, err := os.ReadFile(filepath.Join(langDir, f.Name()))
				if err != nil {
					return err
				}
				if err := os.WriteFile(filepath.Join(dstDir, f.Name()), data, 0o644); err != nil {
					return err
				}
			}
		}
		os.RemoveAll(base)
	}
	return nil
}

func cleanupHelpers(targets []helperTarget) {
	for _, t := range targets {
		os.Remove(filepath.Join(t.Dir, helperTestFile))
	}
}

// funImportPath 从模块 go.mod 推断 fun 框架导入路径:
// 模块路径沿革：v1.4.4 迁至 chiyiyilab/fun，v1.6.1 起迁至 chiyilab/fun；旧项目 cyi-cc/fun。生成物按项目实际路径适配
func funImportPath(moduleRoot string) string {
	data, err := os.ReadFile(filepath.Join(moduleRoot, "go.mod"))
	if err != nil {
		return "github.com/chiyilab/fun"
	}
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		for _, f := range strings.Fields(line) {
			if f == "github.com/chiyilab/fun" || f == "github.com/chiyiyilab/fun" || f == "github.com/cyi-cc/fun" {
				return f
			}
		}
	}
	return "github.com/chiyilab/fun"
}

func writeHelperTest(t helperTarget, funPath, slug string) error {
	// 汇总需要的外部导入(去重,按路径排序)
	imports := map[string]string{} // alias → path
	for _, r := range t.Refs {
		if r.Alias != "" {
			imports[r.Alias] = r.Import
		}
	}
	paths := make([]string, 0, len(imports))
	for _, p := range imports {
		paths = append(paths, p)
	}
	sort.Strings(paths)
	aliasOf := func(path string) string {
		for a, p := range imports {
			if p == path {
				return a
			}
		}
		return ""
	}

	var imp, binds strings.Builder
	imp.WriteString("\t\"os\"\n\t\"path/filepath\"\n\t\"testing\"\n\n")
	fmt.Fprintf(&imp, "\t%q\n", funPath)
	for _, p := range paths {
		fmt.Fprintf(&imp, "\t%s %q\n", aliasOf(p), p)
	}
	for _, r := range t.Refs {
		if r.Alias != "" {
			fmt.Fprintf(&binds, "\tf.BindServiceForGen(&%s.%s{})\n", r.Alias, r.TypeName)
		} else {
			fmt.Fprintf(&binds, "\tf.BindServiceForGen(&%s{})\n", r.TypeName)
		}
	}

	src := fmt.Sprintf(`// fun-cli 临时采集辅助(自动生成,执行完即删除)
package %s

import (
%s)

func %s(t *testing.T) {
	f := fun.New()
%s	fun.SetOutput(filepath.Join(os.Getenv("FUN_OUT"), "%s"))
	switch os.Getenv("FUN_LANG") {
	case "ts":
		fun.GenCode(fun.GenTs{})
	case "go":
		fun.GenCode(fun.GenGo{})
	default:
		fun.GenCode(fun.GenGo{}, fun.GenTs{})
	}
}
`, t.Pkg, imp.String(), helperTestName, binds.String(), slug)
	return os.WriteFile(filepath.Join(t.Dir, helperTestFile), []byte(src), 0o644)
}
