package detector

import (
	"fmt"
	"hash/fnv"
	"sort"
	"strings"

	"dupdetector/internal/tokenizer"
)

const (
	ROLLING_BASE = 16777619
	ROLLING_MOD  = 1000000007
)

type Occurrence struct {
	FilePath    string
	StartLine   int
	EndLine     int
	TokenStart  int
	TokenEnd    int
	SourceLines []string
}

type DuplicateGroup struct {
	ID          int
	Hash        string
	Occurrences []Occurrence
	LineCount   int
	TokenCount  int
}

type Detector struct {
	windowSize int
	minLines   int
	minCount   int
}

type hashEntry struct {
	hash       string
	fileIdx    int
	startToken int
	endToken   int
	startLine  int
	endLine    int
	tokenCount int
}

type hashKey struct {
	hash    string
	lineLen int
}

type lineInfo struct {
	lineNum   int
	hash      uint64
	firstTok  int
	lastTok   int
	tokenCnt  int
}

func NewDetector(windowSize, minLines, minCount int) *Detector {
	return &Detector{
		windowSize: windowSize,
		minLines:   minLines,
		minCount:   minCount,
	}
}

func (d *Detector) Detect(files []*tokenizer.FileTokens) []DuplicateGroup {
	hashMap := make(map[hashKey][]hashEntry)

	for fileIdx, ft := range files {
		entries := d.processFile(ft, fileIdx)
		for _, entry := range entries {
			key := hashKey{hash: entry.hash, lineLen: entry.endLine - entry.startLine + 1}
			hashMap[key] = append(hashMap[key], entry)
		}
	}

	groups := d.buildGroups(hashMap, files)
	groups = d.mergeOverlappingGroups(groups)
	groups = d.filterGroups(groups)
	groups = d.mergeAdjacentDuplicates(groups)
	sortGroups(groups)

	return groups
}

func (d *Detector) processFile(ft *tokenizer.FileTokens, fileIdx int) []hashEntry {
	var entries []hashEntry
	tokens := ft.Tokens

	if len(tokens) == 0 {
		return entries
	}

	lineInfos := buildLineInfos(tokens)

	if len(lineInfos) < d.minLines {
		return entries
	}

	power := powMod(ROLLING_BASE, uint64(d.windowSize-1), ROLLING_MOD)

	currentHash := uint64(0)
	for i := 0; i < d.windowSize && i < len(lineInfos); i++ {
		currentHash = (currentHash * ROLLING_BASE + lineInfos[i].hash) % ROLLING_MOD
	}

	if d.windowSize <= len(lineInfos) {
		startLine := lineInfos[0].lineNum
		endLine := lineInfos[d.windowSize-1].lineNum
		lineCount := endLine - startLine + 1

		if lineCount >= d.minLines {
			entries = append(entries, createHashEntry(
				fileIdx,
				lineInfos[0].firstTok,
				lineInfos[d.windowSize-1].lastTok,
				startLine,
				endLine,
				currentHash,
			))
		}
	}

	for i := d.windowSize; i < len(lineInfos); i++ {
		oldLineHash := lineInfos[i-d.windowSize].hash
		newLineHash := lineInfos[i].hash

		currentHash = ((currentHash - oldLineHash * power) % ROLLING_MOD + ROLLING_MOD) % ROLLING_MOD
		currentHash = (currentHash * ROLLING_BASE + newLineHash) % ROLLING_MOD

		startIdx := i - d.windowSize + 1
		startLine := lineInfos[startIdx].lineNum
		endLine := lineInfos[i].lineNum
		lineCount := endLine - startLine + 1

		if lineCount >= d.minLines {
			entries = append(entries, createHashEntry(
				fileIdx,
				lineInfos[startIdx].firstTok,
				lineInfos[i].lastTok,
				startLine,
				endLine,
				currentHash,
			))
		}
	}

	return entries
}

func createHashEntry(fileIdx, startTok, endTok, startLine, endLine int, hash uint64) hashEntry {
	return hashEntry{
		hash:       fmt.Sprintf("%x", hash),
		fileIdx:    fileIdx,
		startToken: startTok,
		endToken:   endTok,
		startLine:  startLine,
		endLine:    endLine,
		tokenCount: endTok - startTok + 1,
	}
}

func buildLineInfos(tokens []tokenizer.Token) []lineInfo {
	lineMap := make(map[int][]int)
	for i, tok := range tokens {
		lineMap[tok.Line] = append(lineMap[tok.Line], i)
	}

	lines := make([]int, 0, len(lineMap))
	for k := range lineMap {
		lines = append(lines, k)
	}
	sort.Ints(lines)

	infos := make([]lineInfo, 0, len(lines))
	for _, lineNum := range lines {
		tokIdxs := lineMap[lineNum]
		firstTok := tokIdxs[0]
		lastTok := tokIdxs[len(tokIdxs)-1]

		h := fnv.New64a()
		for i := firstTok; i <= lastTok; i++ {
			tok := tokens[i]
			if tok.Type == tokenizer.TokenComment {
				continue
			}
			h.Write([]byte(tok.Value))
			h.Write([]byte{0})
			h.Write([]byte{byte(tok.Type)})
			h.Write([]byte{0})
		}
		lineHash := h.Sum64() % ROLLING_MOD
		if lineHash == 0 {
			lineHash = 1
		}

		infos = append(infos, lineInfo{
			lineNum:  lineNum,
			hash:     lineHash,
			firstTok: firstTok,
			lastTok:  lastTok,
			tokenCnt: lastTok - firstTok + 1,
		})
	}

	return infos
}

func powMod(base, exp, mod uint64) uint64 {
	result := uint64(1)
	base = base % mod
	for exp > 0 {
		if exp&1 == 1 {
			result = (result * base) % mod
		}
		base = (base * base) % mod
		exp >>= 1
	}
	return result
}

func (d *Detector) buildGroups(hashMap map[hashKey][]hashEntry, files []*tokenizer.FileTokens) []DuplicateGroup {
	var groups []DuplicateGroup
	groupID := 0

	for key, entries := range hashMap {
		if len(entries) < d.minCount {
			continue
		}

		uniqueEntries := removeDuplicateEntries(entries)
		if len(uniqueEntries) < d.minCount {
			continue
		}

		group := DuplicateGroup{
			ID:        groupID,
			Hash:      key.hash,
			LineCount: key.lineLen,
		}
		groupID++

		for _, entry := range uniqueEntries {
			ft := files[entry.fileIdx]
			sourceLines := getSourceLines(ft, entry.startLine, entry.endLine)

			group.Occurrences = append(group.Occurrences, Occurrence{
				FilePath:    ft.Path,
				StartLine:   entry.startLine,
				EndLine:     entry.endLine,
				TokenStart:  entry.startToken,
				TokenEnd:    entry.endToken,
				SourceLines: sourceLines,
			})
			group.TokenCount = entry.tokenCount
		}

		groups = append(groups, group)
	}

	return groups
}

func removeDuplicateEntries(entries []hashEntry) []hashEntry {
	seen := make(map[string]bool)
	var unique []hashEntry

	for _, entry := range entries {
		key := fmt.Sprintf("%d:%d-%d", entry.fileIdx, entry.startLine, entry.endLine)
		if !seen[key] {
			seen[key] = true
			unique = append(unique, entry)
		}
	}

	return unique
}

func getSourceLines(ft *tokenizer.FileTokens, startLine, endLine int) []string {
	var lines []string
	for i := startLine - 1; i <= endLine-1 && i < len(ft.Lines); i++ {
		if i >= 0 {
			lines = append(lines, ft.Lines[i])
		}
	}
	return lines
}

func (d *Detector) mergeOverlappingGroups(groups []DuplicateGroup) []DuplicateGroup {
	if len(groups) < 2 {
		return groups
	}

	groupMap := make(map[string]*DuplicateGroup)
	var merged []DuplicateGroup

	for i := range groups {
		sig := getGroupSignature(groups[i])

		if existing, ok := groupMap[sig]; ok {
			mergedOcc := mergeOccurrences(existing.Occurrences, groups[i].Occurrences)
			existing.Occurrences = mergedOcc
			if groups[i].LineCount > existing.LineCount {
				existing.LineCount = groups[i].LineCount
				existing.TokenCount = groups[i].TokenCount
			}
		} else {
			groupCopy := groups[i]
			groupMap[sig] = &groupCopy
			merged = append(merged, groupCopy)
		}
	}

	return merged
}

func (d *Detector) mergeAdjacentDuplicates(groups []DuplicateGroup) []DuplicateGroup {
	if len(groups) < 2 {
		return groups
	}

	var result []DuplicateGroup
	used := make(map[int]bool)

	for i := 0; i < len(groups); i++ {
		if used[i] {
			continue
		}

		current := groups[i]
		used[i] = true

		for j := i + 1; j < len(groups); j++ {
			if used[j] {
				continue
			}

			if canMergeGroups(&current, &groups[j]) {
				current = mergeTwoGroups(current, groups[j])
				used[j] = true
			}
		}

		result = append(result, current)
	}

	return result
}

func canMergeGroups(a, b *DuplicateGroup) bool {
	if len(a.Occurrences) != len(b.Occurrences) {
		return false
	}

	matches := 0
	for _, occA := range a.Occurrences {
		for _, occB := range b.Occurrences {
			if occA.FilePath == occB.FilePath {
				if occA.EndLine+1 == occB.StartLine || occB.EndLine+1 == occA.StartLine {
					matches++
				}
			}
		}
	}

	return matches == len(a.Occurrences)
}

func mergeTwoGroups(a, b DuplicateGroup) DuplicateGroup {
	merged := DuplicateGroup{
		ID:        a.ID,
		Hash:      a.Hash + "|" + b.Hash,
		LineCount: a.LineCount + b.LineCount,
		TokenCount: a.TokenCount + b.TokenCount,
	}

	type occKey struct {
		file      string
		startLine int
	}
	occMap := make(map[occKey]Occurrence)

	for _, occ := range a.Occurrences {
		key := occKey{occ.FilePath, occ.StartLine}
		occMap[key] = occ
	}

	for _, occB := range b.Occurrences {
		mergedOcc := occB
		for key, occA := range occMap {
			if key.file == occB.FilePath {
				if occA.EndLine+1 == occB.StartLine {
					mergedOcc = Occurrence{
						FilePath:    occA.FilePath,
						StartLine:   occA.StartLine,
						EndLine:     occB.EndLine,
						TokenStart:  occA.TokenStart,
						TokenEnd:    occB.TokenEnd,
						SourceLines: append(occA.SourceLines, occB.SourceLines...),
					}
					delete(occMap, key)
					break
				} else if occB.EndLine+1 == occA.StartLine {
					mergedOcc = Occurrence{
						FilePath:    occA.FilePath,
						StartLine:   occB.StartLine,
						EndLine:     occA.EndLine,
						TokenStart:  occB.TokenStart,
						TokenEnd:    occA.TokenEnd,
						SourceLines: append(occB.SourceLines, occA.SourceLines...),
					}
					delete(occMap, key)
					break
				}
			}
		}
		merged.Occurrences = append(merged.Occurrences, mergedOcc)
	}

	for _, occ := range occMap {
		merged.Occurrences = append(merged.Occurrences, occ)
	}

	sort.Slice(merged.Occurrences, func(i, j int) bool {
		if merged.Occurrences[i].FilePath != merged.Occurrences[j].FilePath {
			return merged.Occurrences[i].FilePath < merged.Occurrences[j].FilePath
		}
		return merged.Occurrences[i].StartLine < merged.Occurrences[j].StartLine
	})

	return merged
}

func getGroupSignature(g DuplicateGroup) string {
	if len(g.Occurrences) == 0 {
		return g.Hash
	}

	var parts []string
	for _, occ := range g.Occurrences {
		parts = append(parts, fmt.Sprintf("%s:%d", occ.FilePath, occ.StartLine))
	}
	sort.Strings(parts)
	return strings.Join(parts, "|")
}

func mergeOccurrences(a, b []Occurrence) []Occurrence {
	seen := make(map[string]Occurrence)

	for _, occ := range a {
		key := fmt.Sprintf("%s:%d-%d", occ.FilePath, occ.StartLine, occ.EndLine)
		seen[key] = occ
	}

	for _, occ := range b {
		key := fmt.Sprintf("%s:%d-%d", occ.FilePath, occ.StartLine, occ.EndLine)
		if existing, ok := seen[key]; ok {
			if occ.EndLine-occ.StartLine > existing.EndLine-existing.StartLine {
				seen[key] = occ
			}
		} else {
			seen[key] = occ
		}
	}

	result := make([]Occurrence, 0, len(seen))
	for _, occ := range seen {
		result = append(result, occ)
	}

	sort.Slice(result, func(i, j int) bool {
		if result[i].FilePath != result[j].FilePath {
			return result[i].FilePath < result[j].FilePath
		}
		return result[i].StartLine < result[j].StartLine
	})

	return result
}

func (d *Detector) filterGroups(groups []DuplicateGroup) []DuplicateGroup {
	var filtered []DuplicateGroup

	for _, group := range groups {
		if len(group.Occurrences) < d.minCount {
			continue
		}
		if group.LineCount < d.minLines {
			continue
		}
		if hasSelfOverlap(group) {
			continue
		}
		filtered = append(filtered, group)
	}

	return filtered
}

func hasSelfOverlap(g DuplicateGroup) bool {
	for i := 0; i < len(g.Occurrences); i++ {
		for j := i + 1; j < len(g.Occurrences); j++ {
			if g.Occurrences[i].FilePath == g.Occurrences[j].FilePath {
				a := g.Occurrences[i]
				b := g.Occurrences[j]
				if a.StartLine <= b.EndLine && b.StartLine <= a.EndLine {
					return true
				}
			}
		}
	}
	return false
}

func sortGroups(groups []DuplicateGroup) {
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].LineCount != groups[j].LineCount {
			return groups[i].LineCount > groups[j].LineCount
		}
		return len(groups[i].Occurrences) > len(groups[j].Occurrences)
	})
}
