package main

import (
	"fmt"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type benchmarkCorpus struct {
	name  string
	path  string
	query string
	bytes int64
}

func BenchmarkSearchMethods(b *testing.B) {
	corpora := []benchmarkCorpus{
		newBenchmarkFileCorpus(b, "single-large-file", 20_000, 18, "needle", 100),
		newBenchmarkDirectoryCorpus(b, "many-small-files", 200, 100, 12, "needle", 100),
		newBenchmarkDirectoryCorpus(b, "sparse-matches", 25, 2_000, 18, "needle", 200),
		newBenchmarkDirectoryCorpus(b, "no-matches", 25, 2_000, 18, "absent", 0),
	}

	for methodName, method := range searchMethods {
		b.Run(string(methodName), func(b *testing.B) {
			for _, corpus := range corpora {
				b.Run(corpus.name, func(b *testing.B) {
					b.ReportAllocs()
					b.SetBytes(corpus.bytes)
					b.ResetTimer()

					for i := 0; i < b.N; i++ {
						if err := method(corpus.path, corpus.query, io.Discard); err != nil {
							b.Fatal(err)
						}
					}
				})
			}
		})
	}
}

func newBenchmarkFileCorpus(b *testing.B, name string, lines int, wordsPerLine int, query string, matchEvery int) benchmarkCorpus {
	b.Helper()

	dir := filepath.Join(b.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		b.Fatalf("create corpus directory: %v", err)
	}

	path := filepath.Join(dir, "document.txt")
	bytes := writeBenchmarkFile(b, path, lines, wordsPerLine, query, matchEvery, 1)

	return benchmarkCorpus{
		name:  name,
		path:  path,
		query: query,
		bytes: bytes,
	}
}

func newBenchmarkDirectoryCorpus(b *testing.B, name string, files int, linesPerFile int, wordsPerLine int, query string, matchEvery int) benchmarkCorpus {
	b.Helper()

	dir := filepath.Join(b.TempDir(), name)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		b.Fatalf("create corpus directory: %v", err)
	}

	var bytes int64
	for i := 0; i < files; i++ {
		path := filepath.Join(dir, fmt.Sprintf("document_%04d.txt", i+1))
		bytes += writeBenchmarkFile(b, path, linesPerFile, wordsPerLine, query, matchEvery, uint64(i+1))
	}

	return benchmarkCorpus{
		name:  name,
		path:  dir,
		query: query,
		bytes: bytes,
	}
}

func writeBenchmarkFile(b *testing.B, path string, lines int, wordsPerLine int, query string, matchEvery int, seed uint64) int64 {
	b.Helper()

	var builder strings.Builder
	rng := rand.New(rand.NewPCG(seed, seed+100))
	for line := 1; line <= lines; line++ {
		for word := 0; word < wordsPerLine; word++ {
			if word > 0 {
				builder.WriteByte(' ')
			}
			if matchEvery > 0 && line%matchEvery == 0 && word == wordsPerLine/2 {
				builder.WriteString(query)
				continue
			}
			builder.WriteString(benchmarkWords[rng.IntN(len(benchmarkWords))])
		}
		builder.WriteByte('\n')
	}

	content := []byte(builder.String())
	if err := os.WriteFile(path, content, 0o644); err != nil {
		b.Fatalf("write benchmark file: %v", err)
	}

	return int64(len(content))
}

var benchmarkWords = []string{
	"able", "about", "above", "accept", "account", "across", "action", "active",
	"actual", "address", "adjust", "after", "again", "against", "agent", "agree",
	"almost", "alone", "along", "already", "always", "amount", "answer", "appear",
	"apply", "area", "around", "arrive", "article", "artist", "asset", "attack",
	"author", "avoid", "balance", "basic", "become", "before", "begin", "behind",
	"belief", "better", "beyond", "border", "branch", "bright", "bring", "budget",
	"build", "business", "camera", "cancel", "carbon", "career", "carry", "cause",
	"center", "change", "charge", "choice", "choose", "circle", "citizen", "claim",
	"clear", "client", "close", "collect", "color", "common", "company", "compare",
	"complex", "concern", "condition", "connect", "control", "corner", "course",
	"create", "culture", "current", "custom", "damage", "debate", "decide",
	"degree", "demand", "depend", "design", "detail", "develop", "device",
}
