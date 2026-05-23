package report

import (
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"dupdetector/internal/detector"
)

const htmlTemplate = `<!DOCTYPE html>
<html lang="zh-CN">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>代码重复检测报告</title>
    <style>
        * {
            margin: 0;
            padding: 0;
            box-sizing: border-box;
        }
        body {
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, 'Helvetica Neue', Arial, sans-serif;
            background: #f5f5f5;
            color: #333;
            line-height: 1.6;
        }
        .container {
            max-width: 1400px;
            margin: 0 auto;
            padding: 20px;
        }
        header {
            background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
            color: white;
            padding: 30px;
            border-radius: 10px;
            margin-bottom: 30px;
        }
        header h1 {
            font-size: 28px;
            margin-bottom: 10px;
        }
        .stats {
            display: grid;
            grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
            gap: 20px;
            margin-bottom: 30px;
        }
        .stat-card {
            background: white;
            padding: 20px;
            border-radius: 10px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            text-align: center;
        }
        .stat-card .number {
            font-size: 36px;
            font-weight: bold;
            color: #667eea;
        }
        .stat-card .label {
            color: #666;
            margin-top: 5px;
        }
        .group {
            background: white;
            border-radius: 10px;
            margin-bottom: 20px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            overflow: hidden;
        }
        .group-header {
            background: #f8f9fa;
            padding: 15px 20px;
            border-bottom: 1px solid #e9ecef;
            cursor: pointer;
            display: flex;
            justify-content: space-between;
            align-items: center;
        }
        .group-header:hover {
            background: #e9ecef;
        }
        .group-title {
            font-weight: 600;
            color: #333;
        }
        .group-meta {
            font-size: 14px;
            color: #666;
        }
        .group-meta span {
            margin-left: 15px;
            padding: 3px 10px;
            background: #e7f3ff;
            color: #0066cc;
            border-radius: 4px;
            font-size: 12px;
        }
        .group-content {
            padding: 20px;
            display: none;
        }
        .group-content.open {
            display: block;
        }
        .occurrences {
            display: grid;
            grid-template-columns: 1fr 1fr;
            gap: 20px;
        }
        @media (max-width: 1000px) {
            .occurrences {
                grid-template-columns: 1fr;
            }
        }
        .occurrence {
            background: #fafafa;
            border: 1px solid #e0e0e0;
            border-radius: 8px;
            overflow: hidden;
        }
        .occurrence-header {
            background: #fff3cd;
            padding: 10px 15px;
            font-size: 13px;
            color: #856404;
            font-family: 'Monaco', 'Menlo', monospace;
            border-bottom: 1px solid #ffeeba;
            word-break: break-all;
        }
        .code-block {
            font-family: 'Monaco', 'Menlo', 'Ubuntu Mono', monospace;
            font-size: 13px;
            line-height: 1.5;
            overflow-x: auto;
            max-height: 400px;
            overflow-y: auto;
        }
        .code-line {
            display: flex;
            padding: 0;
            margin: 0;
        }
        .line-number {
            background: #f5f5f5;
            color: #999;
            padding: 2px 10px;
            text-align: right;
            min-width: 50px;
            user-select: none;
            border-right: 1px solid #e0e0e0;
        }
        .line-content {
            padding: 2px 15px;
            flex: 1;
            white-space: pre;
        }
        .code-line.duplicate .line-content {
            background: rgba(255, 193, 7, 0.2);
        }
        .toggle-icon {
            transition: transform 0.3s;
        }
        .toggle-icon.open {
            transform: rotate(90deg);
        }
        .nav {
            position: sticky;
            top: 0;
            background: white;
            padding: 15px 20px;
            border-radius: 10px;
            margin-bottom: 20px;
            box-shadow: 0 2px 10px rgba(0,0,0,0.1);
            z-index: 100;
        }
        .nav button {
            padding: 8px 16px;
            margin-right: 10px;
            border: none;
            background: #667eea;
            color: white;
            border-radius: 5px;
            cursor: pointer;
            font-size: 14px;
        }
        .nav button:hover {
            background: #5568d3;
        }
        pre {
            margin: 0;
        }
    </style>
</head>
<body>
    <div class="container">
        <header>
            <h1>🔍 代码重复检测报告</h1>
            <p>共检测到 {{.TotalGroups}} 组重复代码，{{.TotalOccurrences}} 处出现</p>
        </header>

        <div class="stats">
            <div class="stat-card">
                <div class="number">{{.TotalGroups}}</div>
                <div class="label">重复组数量</div>
            </div>
            <div class="stat-card">
                <div class="number">{{.TotalOccurrences}}</div>
                <div class="label">重复出现次数</div>
            </div>
            <div class="stat-card">
                <div class="number">{{.TotalLines}}</div>
                <div class="label">涉及重复行数</div>
            </div>
            <div class="stat-card">
                <div class="number">{{.TotalFiles}}</div>
                <div class="label">涉及文件数</div>
            </div>
        </div>

        <div class="nav">
            <button onclick="toggleAll(true)">展开全部</button>
            <button onclick="toggleAll(false)">收起全部</button>
        </div>

        {{range $idx, $group := .Groups}}
        <div class="group">
            <div class="group-header" onclick="toggleGroup({{$idx}})">
                <div class="group-title">
                    <span class="toggle-icon" id="toggle-{{$idx}}">▶</span>
                    重复组 #{{$idx}}
                </div>
                <div class="group-meta">
                    <span>{{$group.LineCount}} 行</span>
                    <span>{{$group.TokenCount}} 个 token</span>
                    <span>{{len $group.Occurrences}} 处出现</span>
                </div>
            </div>
            <div class="group-content" id="content-{{$idx}}">
                <div class="occurrences">
                    {{range $occ := $group.Occurrences}}
                    <div class="occurrence">
                        <div class="occurrence-header">
                            📄 {{$occ.FilePath}}:{{$occ.StartLine}}-{{$occ.EndLine}}
                        </div>
                        <div class="code-block">
                            {{range $lineIdx, $line := $occ.SourceLines}}
                            <div class="code-line duplicate">
                                <span class="line-number">{{add $occ.StartLine $lineIdx}}</span>
                                <span class="line-content">{{escape $line}}</span>
                            </div>
                            {{end}}
                        </div>
                    </div>
                    {{end}}
                </div>
            </div>
        </div>
        {{end}}
    </div>

    <script>
        function toggleGroup(idx) {
            const content = document.getElementById('content-' + idx);
            const toggle = document.getElementById('toggle-' + idx);
            content.classList.toggle('open');
            toggle.classList.toggle('open');
        }

        function toggleAll(open) {
            const contents = document.querySelectorAll('.group-content');
            const toggles = document.querySelectorAll('.toggle-icon');
            contents.forEach(c => {
                if (open) c.classList.add('open');
                else c.classList.remove('open');
            });
            toggles.forEach(t => {
                if (open) t.classList.add('open');
                else t.classList.remove('open');
            });
        }
    </script>
</body>
</html>`

type ReportData struct {
	TotalGroups      int
	TotalOccurrences int
	TotalLines       int
	TotalFiles       int
	Groups           []detector.DuplicateGroup
}

func PrintConsoleReport(groups []detector.DuplicateGroup, minCount int) {
	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("                          代码重复检测结果")
	fmt.Println(strings.Repeat("=", 80))

	if len(groups) == 0 {
		fmt.Println("\n✅ 未检测到重复代码块")
		return
	}

	totalOccurrences := 0
	totalLines := 0
	fileSet := make(map[string]bool)

	for _, g := range groups {
		totalOccurrences += len(g.Occurrences)
		totalLines += g.LineCount * len(g.Occurrences)
		for _, occ := range g.Occurrences {
			fileSet[occ.FilePath] = true
		}
	}

	fmt.Printf("\n📊 统计信息:\n")
	fmt.Printf("   重复组数量: %d\n", len(groups))
	fmt.Printf("   重复出现次数: %d\n", totalOccurrences)
	fmt.Printf("   涉及重复行数: %d\n", totalLines)
	fmt.Printf("   涉及文件数: %d\n\n", len(fileSet))

	for i, g := range groups {
		fmt.Printf("%s\n", strings.Repeat("-", 80))
		fmt.Printf("🔶 重复组 #%d\n", i)
		fmt.Printf("   行数: %d, Token数: %d, 出现次数: %d\n",
			g.LineCount, g.TokenCount, len(g.Occurrences))
		fmt.Printf("   哈希: %s\n\n", g.Hash)

		sort.Slice(g.Occurrences, func(a, b int) bool {
			if g.Occurrences[a].FilePath != g.Occurrences[b].FilePath {
				return g.Occurrences[a].FilePath < g.Occurrences[b].FilePath
			}
			return g.Occurrences[a].StartLine < g.Occurrences[b].StartLine
		})

		for j, occ := range g.Occurrences {
			fmt.Printf("   📍 出现 #%d: %s:%d-%d\n",
				j+1, formatPath(occ.FilePath), occ.StartLine, occ.EndLine)

			if j < 2 && len(occ.SourceLines) > 0 {
				fmt.Println()
				for lineIdx, line := range occ.SourceLines {
					if lineIdx > 3 {
						fmt.Printf("      ... (%d more lines)\n", len(occ.SourceLines)-lineIdx)
						break
					}
					fmt.Printf("      %4d | %s\n", occ.StartLine+lineIdx, truncateString(line, 60))
				}
				fmt.Println()
			}
		}
	}

	fmt.Println(strings.Repeat("=", 80))
}

func GenerateHTMLReport(groups []detector.DuplicateGroup, outputPath string) error {
	totalOccurrences := 0
	totalLines := 0
	fileSet := make(map[string]bool)

	for _, g := range groups {
		totalOccurrences += len(g.Occurrences)
		totalLines += g.LineCount * len(g.Occurrences)
		for _, occ := range g.Occurrences {
			fileSet[occ.FilePath] = true
		}
	}

	data := ReportData{
		TotalGroups:      len(groups),
		TotalOccurrences: totalOccurrences,
		TotalLines:       totalLines,
		TotalFiles:       len(fileSet),
		Groups:           groups,
	}

	funcMap := template.FuncMap{
		"add": func(a, b int) int {
			return a + b
		},
		"escape": func(s string) string {
			s = strings.ReplaceAll(s, "&", "&amp;")
			s = strings.ReplaceAll(s, "<", "&lt;")
			s = strings.ReplaceAll(s, ">", "&gt;")
			s = strings.ReplaceAll(s, "\"", "&quot;")
			s = strings.ReplaceAll(s, "'", "&#39;")
			return s
		},
	}

	tmpl, err := template.New("report").Funcs(funcMap).Parse(htmlTemplate)
	if err != nil {
		return fmt.Errorf("parsing template: %w", err)
	}

	absPath, err := filepath.Abs(outputPath)
	if err == nil {
		outputPath = absPath
	}

	dir := filepath.Dir(outputPath)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("creating directory: %w", err)
	}

	file, err := os.Create(outputPath)
	if err != nil {
		return fmt.Errorf("creating file: %w", err)
	}
	defer file.Close()

	if err := tmpl.Execute(file, data); err != nil {
		return fmt.Errorf("executing template: %w", err)
	}

	return nil
}

func formatPath(path string) string {
	home, err := os.UserHomeDir()
	if err == nil && strings.HasPrefix(path, home) {
		return "~" + path[len(home):]
	}
	return path
}

func truncateString(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	return string(runes[:maxLen]) + "..."
}
