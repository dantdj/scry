package main

import (
	"bufio"
	"flag"
	"fmt"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var wordList = []string{
	"able", "about", "above", "accept", "account", "across", "action", "active",
	"actual", "address", "adjust", "after", "again", "against", "agent", "agree",
	"almost", "alone", "along", "already", "always", "amount", "animal", "answer",
	"appear", "apply", "area", "around", "arrive", "article", "artist", "asset",
	"attack", "author", "avoid", "balance", "basic", "become", "before", "begin",
	"behind", "belief", "better", "beyond", "border", "branch", "bright", "bring",
	"budget", "build", "business", "camera", "cancel", "carbon", "career", "carry",
	"cause", "center", "change", "charge", "choice", "choose", "church", "circle",
	"citizen", "claim", "clear", "client", "close", "collect", "color", "common",
	"company", "compare", "complex", "concern", "condition", "connect", "control",
	"corner", "course", "create", "culture", "current", "custom", "damage", "debate",
	"decide", "degree", "demand", "depend", "design", "detail", "develop", "device",
	"difference", "direct", "discover", "discuss", "document", "double", "during",
	"early", "effect", "effort", "either", "energy", "engine", "enough", "enter",
	"entire", "evening", "event", "example", "expect", "expert", "explain", "factor",
	"family", "famous", "federal", "figure", "final", "finance", "finger", "finish",
	"follow", "force", "foreign", "forget", "former", "forward", "friend", "future",
	"garden", "general", "global", "ground", "growth", "handle", "happen", "health",
	"history", "impact", "include", "increase", "indeed", "inside", "instead",
	"interest", "involve", "issue", "itself", "knowledge", "language", "large",
	"later", "leader", "learn", "least", "legal", "letter", "likely", "listen",
	"little", "local", "machine", "manage", "market", "matter", "measure", "media",
	"method", "middle", "minute", "model", "modern", "moment", "money", "month",
	"morning", "mother", "movement", "natural", "nearly", "network", "notice",
	"number", "object", "office", "option", "order", "outside", "owner", "paper",
	"parent", "pattern", "people", "perform", "period", "person", "picture", "place",
	"plant", "policy", "popular", "possible", "power", "prepare", "present",
	"pressure", "prevent", "price", "private", "problem", "process", "produce",
	"product", "program", "project", "property", "protect", "provide", "public",
	"purpose", "quality", "question", "quickly", "rather", "reason", "receive",
	"recent", "record", "reduce", "region", "relate", "remain", "remove", "report",
	"require", "research", "resource", "result", "return", "reveal", "science",
	"season", "second", "section", "security", "senior", "series", "service", "share",
	"short", "should", "simple", "single", "social", "source", "space", "special",
	"speech", "spring", "standard", "statement", "station", "strategy", "street",
	"strong", "structure", "student", "subject", "success", "support", "system",
	"table", "teacher", "technology", "term", "theory", "through", "today", "together",
	"toward", "trade", "training", "travel", "treat", "trial", "under", "unit",
	"until", "value", "various", "victim", "voice", "watch", "water", "weapon",
	"weight", "western", "window", "within", "wonder", "worker", "world", "write",
}

func main() {
	var (
		outDir      = flag.String("out", "testdata/generated", "directory to write generated files")
		fileCount   = flag.Int("files", 25, "number of files to generate")
		lineCount   = flag.Int("lines", 2000, "number of lines per file")
		minWords    = flag.Int("min-words", 8, "minimum words per line")
		maxWords    = flag.Int("max-words", 24, "maximum words per line")
		seed        = flag.Int64("seed", time.Now().UnixNano(), "random seed")
		commonTerms = flag.String("terms", "needle,scry,search,index,match,query", "comma-separated terms to inject occasionally")
	)
	flag.Parse()

	if err := validateFlags(*fileCount, *lineCount, *minWords, *maxWords); err != nil {
		fmt.Fprintf(os.Stderr, "generate test data: %v\n", err)
		os.Exit(1)
	}

	terms := splitTerms(*commonTerms)
	rng := rand.New(rand.NewPCG(uint64(*seed), uint64(*seed>>32)))

	if err := os.MkdirAll(*outDir, 0o755); err != nil {
		fmt.Fprintf(os.Stderr, "create output directory: %v\n", err)
		os.Exit(1)
	}

	for i := 1; i <= *fileCount; i++ {
		path := filepath.Join(*outDir, fmt.Sprintf("document_%04d.txt", i))
		if err := writeFile(path, *lineCount, *minWords, *maxWords, terms, rng); err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", path, err)
			os.Exit(1)
		}
	}

	fmt.Printf("Generated %d files in %s using seed %d\n", *fileCount, *outDir, *seed)
}

func validateFlags(fileCount, lineCount, minWords, maxWords int) error {
	switch {
	case fileCount < 1:
		return fmt.Errorf("-files must be at least 1")
	case lineCount < 1:
		return fmt.Errorf("-lines must be at least 1")
	case minWords < 1:
		return fmt.Errorf("-min-words must be at least 1")
	case maxWords < minWords:
		return fmt.Errorf("-max-words must be greater than or equal to -min-words")
	default:
		return nil
	}
}

func splitTerms(input string) []string {
	var terms []string
	for _, term := range strings.Split(input, ",") {
		term = strings.TrimSpace(term)
		if term != "" {
			terms = append(terms, term)
		}
	}
	return terms
}

func writeFile(path string, lineCount, minWords, maxWords int, terms []string, rng *rand.Rand) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for line := 0; line < lineCount; line++ {
		wordCount := minWords + rng.IntN(maxWords-minWords+1)
		words := make([]string, wordCount)
		for i := range words {
			words[i] = wordList[rng.IntN(len(wordList))]
		}

		if len(terms) > 0 && rng.IntN(100) < 12 {
			words[rng.IntN(len(words))] = terms[rng.IntN(len(terms))]
		}

		if _, err := fmt.Fprintln(writer, strings.Join(words, " ")); err != nil {
			return err
		}
	}

	return nil
}
