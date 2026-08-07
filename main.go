package main

import (
	"bufio"
	"fmt"
	"os"
)

// 从输入里读出所有行，按模式去重后输出。
// mode="all" 全局去重；mode="adj" 只合并相邻重复行（像 unix 的 uniq）。
func uniqLines(lines []string, mode string, count bool) []string {
	seen := map[string]bool{}
	var out []string
	for _, l := range lines {
		switch mode {
		case "adj":
			if len(out) > 0 && out[len(out)-1] == l {
				continue
			}
			out = append(out, l)
		default:
			if seen[l] {
				continue
			}
			seen[l] = true
			out = append(out, l)
		}
	}
	if count {
		// 统计每个去重后行的出现次数，重新拼成 "次数 行"
		freq := map[string]int{}
		for _, l := range lines {
			freq[l]++
		}
		var counted []string
		for _, l := range out {
			counted = append(counted, fmt.Sprintf("%d %s", freq[l], l))
		}
		return counted
	}
	return out
}

func readLines() []string {
	var lines []string
	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func main() {
	mode := "all"
	count := false
	args := os.Args[1:]
	for _, a := range args {
		switch a {
		case "-a", "--all":
			mode = "all"
		case "-d", "--adjacent":
			mode = "adj"
		case "-c", "--count":
			count = true
		case "-h", "--help":
			fmt.Println("go-uniq 去重行")
			fmt.Println("用法: 管道输入 | go run . [-a|-d] [-c]")
			fmt.Println("  -a  全局去重（默认）")
			fmt.Println("  -d  只合并相邻重复行")
			fmt.Println("  -c  顺便统计出现次数")
			return
		}
	}

	for _, l := range uniqLines(readLines(), mode, count) {
		fmt.Println(l)
	}
}
