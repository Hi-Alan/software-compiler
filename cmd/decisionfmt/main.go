// Command decisionfmt 校验（可选：规整）决策简报是否满足 AGENTS-02 §6.1 的七段契约。
//
// 用法：
//
//	decisionfmt -template -name R61-xxx        # 打印空白骨架（§6.6）
//	decisionfmt docs/.../reports/DECISION-*.md # 校验；不合规则退出码 1
//	decisionfmt -w DECISION-xxx.md             # 补齐缺失段（原地重写）
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Alan/SoftwareCompiler/internal/decisionbrief"
)

func main() {
	var (
		write    = flag.Bool("w", false, "补齐缺失段并规整为七段形态（原地重写；存在重复段或段序错乱时拒绝执行）")
		template = flag.Bool("template", false, "打印空白简报骨架后退出")
		name     = flag.String("name", "<轮次>-<短名>", "-template 时的文件名后缀")
	)
	flag.Usage = func() {
		fmt.Fprintln(os.Stderr, "用法: decisionfmt [-w] <brief.md>...")
		fmt.Fprintln(os.Stderr, "      decisionfmt -template [-name R61-xxx]")
		fmt.Fprintln(os.Stderr, "契约: AGENTS-02-decision-model.md §6.1 / §6.6")
		flag.PrintDefaults()
	}
	flag.Parse()

	if *template {
		fmt.Print(decisionbrief.Skeleton(*name))
		return
	}

	paths := flag.Args()
	if len(paths) == 0 {
		flag.Usage()
		os.Exit(2)
	}

	failed := 0
	for _, p := range paths {
		if err := run(p, *write); err != nil {
			fmt.Fprintf(os.Stderr, "FAIL %s\n%v\n", p, err)
			failed++
			continue
		}
		fmt.Printf("OK   %s（七段齐全）\n", p)
	}
	if failed > 0 {
		os.Exit(1)
	}
}

func run(path string, write bool) error {
	raw, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	src := string(raw)

	if write {
		fixed, changes, err := decisionbrief.Fix(src)
		if err != nil {
			return err
		}
		if len(changes) > 0 {
			if err := os.WriteFile(path, []byte(fixed), 0o644); err != nil {
				return err
			}
			for _, c := range changes {
				fmt.Printf("     + %s\n", c)
			}
			src = fixed
		}
	}

	if issues := decisionbrief.Check(src); len(issues) > 0 {
		var b []byte
		for _, i := range issues {
			b = append(b, []byte("     - "+i.String()+"\n")...)
		}
		return fmt.Errorf("%s", string(b))
	}
	return nil
}
