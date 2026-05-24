package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"sort"
)

var varPattern = regexp.MustCompile(`\{\{(\w+)\}\}`)

func extractVars(template string) []string {
	matches := varPattern.FindAllStringSubmatch(template, -1)
	varMap := make(map[string]bool)
	for _, match := range matches {
		if len(match) >= 2 {
			varMap[match[1]] = true
		}
	}
	vars := make([]string, 0, len(varMap))
	for v := range varMap {
		vars = append(vars, v)
	}
	sort.Strings(vars)
	return vars
}

func replaceVars(template string, data map[string]interface{}, missingWarn bool) string {
	return varPattern.ReplaceAllStringFunc(template, func(match string) string {
		sub := varPattern.FindStringSubmatch(match)
		if len(sub) < 2 {
			return match
		}
		varName := sub[1]
		if val, ok := data[varName]; ok {
			return fmt.Sprintf("%v", val)
		}
		if missingWarn {
			fmt.Fprintf(os.Stderr, "变量{{%s}}未提供，保留原占位符\n", varName)
		}
		return match
	})
}

func loadJSON(path string) (map[string]interface{}, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return nil, err
	}

	var data map[string]interface{}
	if err := json.Unmarshal(content, &data); err != nil {
		return nil, err
	}
	return data, nil
}

func loadTemplate(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()

	content, err := io.ReadAll(f)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

func writeOutput(path string, content string) error {
	if path == "" {
		_, err := io.WriteString(os.Stdout, content)
		return err
	}
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = io.WriteString(f, content)
	return err
}

func main() {
	templatePath := flag.String("template", "", "模板文件路径")
	dataPath := flag.String("data", "", "JSON数据文件路径")
	outputPath := flag.String("output", "", "输出文件路径（可选，默认stdout）")
	listVars := flag.Bool("list-vars", false, "列出模板中所有占位符变量")
	flag.Parse()

	if *templatePath == "" {
		fmt.Fprintln(os.Stderr, "错误：必须指定 --template 参数")
		flag.Usage()
		os.Exit(1)
	}

	template, err := loadTemplate(*templatePath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取模板文件失败：%v\n", err)
		os.Exit(1)
	}

	if *listVars {
		vars := extractVars(template)
		if *dataPath != "" {
			data, err := loadJSON(*dataPath)
			if err != nil {
				fmt.Fprintf(os.Stderr, "读取JSON文件失败：%v\n", err)
				os.Exit(1)
			}
			for _, v := range vars {
				if _, ok := data[v]; ok {
					fmt.Printf("%s  ✓ 已提供\n", v)
				} else {
					fmt.Printf("%s  ✗ 缺失\n", v)
				}
			}
		} else {
			for _, v := range vars {
				fmt.Println(v)
			}
		}
		return
	}

	if *dataPath == "" {
		fmt.Fprintln(os.Stderr, "错误：必须指定 --data 参数")
		flag.Usage()
		os.Exit(1)
	}

	data, err := loadJSON(*dataPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "读取JSON文件失败：%v\n", err)
		os.Exit(1)
	}

	result := replaceVars(template, data, true)

	if err := writeOutput(*outputPath, result); err != nil {
		fmt.Fprintf(os.Stderr, "写入输出失败：%v\n", err)
		os.Exit(1)
	}
}
