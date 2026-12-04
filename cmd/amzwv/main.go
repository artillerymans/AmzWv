package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/term"

	"github.com/artillerymans/amzwv/internal/ui"
	"github.com/artillerymans/amzwv/internal/version"
)

const usage = `amzwv — AMZ 水票计算

用法:
  amzwv [--theme=auto|light|dark] [--no-color] [--version] [--help]

参数:
  --theme=auto|light|dark  指定配色主题；auto 跟随终端背景
  --no-color               关闭颜色，保留结构与字重
  --version                输出版本后退出
  --help                   输出本说明后退出

键位:
  Tab / Shift+Tab  下一项 / 上一项
  ↑ / ↓            上一项 / 下一项
  ← / →            在当前输入框内移动光标
  Enter            校验并计算；焦点在产品动作行时执行该动作
  Ctrl+N           添加产品
  Ctrl+C           退出

鼠标:
  点击字段聚焦，点击“+ 添加产品”或“移除”执行动作，滚轮滚动表单。

输入:
  只接受数字与至多一个小数点；数量和箱数只接受整数，粘贴同样过滤。

计算后，分项金额以金色加粗出现在各节标题右侧；应付金额以红色加粗显示在优惠下方。
移除动作显示为 [ 移除 ]；键盘聚焦时底栏提示 Enter 移除。
计算规则常驻界面底部:
  产品申报总额 = Σ(产品单价 × 产品数量)
  运费         = 运费单价 × 货物体积
  税金         = 产品申报总额 × (报税比例 / 100) × (税率 / 100) × 汇率
  贴标费用     = 产品总数量 × 小标单价 + 箱数 × 大标单价
  优惠         = 优惠单价 × 货物体积
  支付金额     = 运费 + 税金 + 贴标费用 - 优惠

百分比输入 20 表示 20%。修改任意输入会清空上一次结果。
`

func main() {
	os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr))
}

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("amzwv", flag.ContinueOnError)
	fs.SetOutput(stderr)
	fs.Usage = func() {}
	theme := fs.String("theme", "auto", "")
	noColor := fs.Bool("no-color", false, "")
	showVersion := fs.Bool("version", false, "")
	showHelp := fs.Bool("help", false, "")

	if err := fs.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			fmt.Fprint(stdout, usage)
			return 0
		}
		fmt.Fprintln(stderr, "amzwv: 参数错误，使用 --help 查看用法")
		return 2
	}
	if fs.NArg() > 0 {
		fmt.Fprintln(stderr, "amzwv: 不接受位置参数，使用 --help 查看用法")
		return 2
	}
	if *showHelp {
		fmt.Fprint(stdout, usage)
		return 0
	}
	if *showVersion {
		fmt.Fprintf(stdout, "amzwv %s\n", version.Version)
		return 0
	}

	var mode ui.ThemeMode
	switch *theme {
	case "auto":
		mode = ui.ThemeAuto
	case "light":
		mode = ui.ThemeLight
	case "dark":
		mode = ui.ThemeDark
	default:
		fmt.Fprintln(stderr, "amzwv: --theme 只能是 auto、light 或 dark")
		return 2
	}

	in, okIn := stdin.(*os.File)
	out, okOut := stdout.(*os.File)
	if !okIn || !okOut || !term.IsTerminal(in.Fd()) || !term.IsTerminal(out.Fd()) {
		fmt.Fprintln(stderr, "amzwv: 请在交互式终端中运行")
		return 1
	}

	model := ui.New(ui.Options{
		Theme:   mode,
		Dark:    mode != ui.ThemeLight,
		NoColor: *noColor || os.Getenv("NO_COLOR") != "",
	})

	program := tea.NewProgram(model, tea.WithInput(in), tea.WithOutput(out))
	if _, err := program.Run(); err != nil {
		if errors.Is(err, tea.ErrInterrupted) || errors.Is(err, tea.ErrProgramKilled) {
			return 0
		}
		fmt.Fprintf(stderr, "amzwv: %v\n", err)
		return 1
	}
	return 0
}
