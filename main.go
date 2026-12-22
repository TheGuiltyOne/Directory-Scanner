package main

import (
	"bufio"
	"flag"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	reset  = "\033[0m"
	red    = "\033[31m"
	green  = "\033[32m"
	yellow = "\033[33m"
	cyan   = "\033[36m"
)

type Result struct {
	Code int
	URL  string
}

func colorFor(code int) string {
	switch {
	case code >= 200 && code < 300:
		return green
	case code >= 300 && code < 400:
		return cyan
	case code == 403:
		return yellow
	case code >= 500:
		return red
	case code == 404:
		return red
	default:
		return yellow
	}
}

func printUsage() {
	fmt.Println("Usage:")
	fmt.Println("  scanner -d <url> -w <wordlist> [-t threads] [-u user-agent] [-o output] [-s]")
	fmt.Println("  scanner <url> <wordlist> [-t threads] [-u user-agent] [-o output] [-s]")
	fmt.Println()
	fmt.Println("Flags:")
	fmt.Println("  -d  Target URL (e.g. http://127.0.0.1:8000)")
	fmt.Println("  -w  Path to wordlist")
	fmt.Println("  -t  Concurrent threads (default 10)")
	fmt.Println("  -u  User-Agent header (default Mozilla/5.0)")
	fmt.Println("  -o  Save results to file")
	fmt.Println("  -s  Show 404 results too")
}

func main() {
	domain := flag.String("d", "", "target url")
	wordlist := flag.String("w", "", "wordlist file")
	threads := flag.Int("t", 10, "threads")
	userAgent := flag.String("u", "Mozilla/5.0", "user-agent")
	output := flag.String("o", "", "output file")
	show404 := flag.Bool("s", false, "show 404s")
	flag.Parse()

	args := flag.Args()
	if *domain == "" && len(args) >= 1 {
		*domain = args[0]
	}
	if *wordlist == "" && len(args) >= 2 {
		*wordlist = args[1]
	}

	if *domain == "" || *wordlist == "" {
		printUsage()
		return
	}

	file, err := os.Open(*wordlist)
	if err != nil {
		fmt.Println("Error: could not open wordlist:", err)
		return
	}
	defer file.Close()

	var words []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		w := strings.TrimSpace(scanner.Text())
		if w != "" {
			words = append(words, w)
		}
	}
	if err := scanner.Err(); err != nil {
		fmt.Println("Error reading wordlist:", err)
		return
	}
	if len(words) == 0 {
		fmt.Println("Wordlist is empty.")
		return
	}

	var outFile *os.File
	if *output != "" {
		outFile, err = os.Create(*output)
		if err != nil {
			fmt.Println("Error: could not create output file:", err)
			return
		}
		defer outFile.Close()
	}

	fmt.Printf("Scanning %s\n", *domain)
	fmt.Printf("Wordlist: %s (%d words)\n", *wordlist, len(words))
	fmt.Printf("Threads: %d | User-Agent: %s\n", *threads, *userAgent)
	if *output != "" {
		fmt.Printf("Output: %s\n", *output)
	}
	fmt.Println(strings.Repeat("-", 50))

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return http.ErrUseLastResponse
		},
	}

	jobs := make(chan string, len(words))
	results := make(chan Result, len(words))
	var completed int64
	start := time.Now()

	var wg sync.WaitGroup
	for i := 0; i < *threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for word := range jobs {
				fullURL := strings.TrimRight(*domain, "/") + "/" + strings.TrimLeft(word, "/")
				req, err := http.NewRequest("GET", fullURL, nil)
				if err == nil {
					req.Header.Set("User-Agent", *userAgent)
					resp, err := client.Do(req)
					if err == nil {
						resp.Body.Close()
						if resp.StatusCode != 404 || *show404 {
							results <- Result{resp.StatusCode, fullURL}
						}
					}
				}
				atomic.AddInt64(&completed, 1)
			}
		}()
	}

	for _, w := range words {
		jobs <- w
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(results)
	}()

	done := make(chan struct{})
	go func() {
		ticker := time.NewTicker(150 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c := atomic.LoadInt64(&completed)
				fmt.Printf("\rStatus: %d / %d scanned...", c, len(words))
			case <-done:
				fmt.Printf("\rStatus: %d / %d scanned. Finished in %s.       \n", len(words), len(words), time.Since(start).Round(time.Millisecond))
				return
			}
		}
	}()

	var all []Result
	for r := range results {
		all = append(all, r)
	}

	close(done)
	time.Sleep(50 * time.Millisecond)

	sort.Slice(all, func(i, j int) bool {
		if all[i].Code != all[j].Code {
			return all[i].Code < all[j].Code
		}
		return all[i].URL < all[j].URL
	})

	fmt.Println(strings.Repeat("-", 50))
	if len(all) == 0 {
		fmt.Println("No results.")
	} else {
		for _, r := range all {
			col := colorFor(r.Code)
			fmt.Printf("%s%d%s  %s\n", col, r.Code, reset, r.URL)
			if outFile != nil {
				fmt.Fprintf(outFile, "%d %s\n", r.Code, r.URL)
			}
		}
	}
	fmt.Println(strings.Repeat("-", 50))
	fmt.Printf("Done. %d results.\n\n", len(all))
}
