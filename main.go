package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
	"golang.org/x/net/proxy"
)

var banner = `
╔══════════════════════════════════════╗
║        TOR SCRAPER - ODEV            ║
║     Dark Web Tarama Araci            ║
╚══════════════════════════════════════╝
`

type Target struct {
	URL         string
	Description string
}

type Result struct {
	URL        string        `json:"url"`
	Status     string        `json:"status"`
	StatusCode int           `json:"status_code"`
	Title      string        `json:"title"`
	Size       int           `json:"size"`
	Error      string        `json:"error,omitempty"`
	Time       time.Time     `json:"time"`
	Duration   time.Duration `json:"duration"`
}

var client *http.Client
var proxyAddr string

func main() {
	targetFile := flag.String("targets", "targets.yaml", "")
	flag.Parse()

	fmt.Println(banner)

	os.MkdirAll("output", 0755)
	os.MkdirAll("logs", 0755)

	fmt.Println("Tor baglantisi kuruluyor...")
	err := connectTor()
	if err != nil {
		fmt.Println("HATA:", err)
		fmt.Println("Tor Browser acik mi kontrol et!")
		return
	}
	fmt.Println("Tor baglantisi kuruldu:", proxyAddr)

	fmt.Println("Hedefler yukleniyor...")
	targets, err := loadTargets(*targetFile)
	if err != nil {
		fmt.Println("Dosya okunamadi:", err)
		return
	}
	fmt.Println(len(targets), "hedef yuklendi")

	if len(targets) == 0 {
		fmt.Println("Hedef yok!")
		return
	}

	fmt.Println()
	fmt.Println("========== TARAMA BASLIYOR ==========")
	fmt.Println()

	start := time.Now()
	results := []Result{}
	ssCount := 0

	for i, t := range targets {
		fmt.Printf("[%d/%d] Taraniyor: %s\n", i+1, len(targets), t.URL)

		r := scanSite(t)
		results = append(results, r)

		if r.Status == "SUCCESS" {
			fmt.Printf("  -> BASARILI (HTTP %d)\n", r.StatusCode)

			folder := makeFolder(t.URL)

			resp, err := client.Get(t.URL)
			if err == nil {
				body, _ := io.ReadAll(resp.Body)
				resp.Body.Close()
				if len(body) > 0 {
					saveHTML(folder, body)
				}
			}

			fmt.Println("  Screenshot aliniyor...")
			file, err := takeScreenshot(t.URL, folder)
			if err != nil {
				fmt.Println("  Screenshot alinamadi:", err)
			} else {
				fmt.Println("  Screenshot kaydedildi:", file)
				ssCount++
			}
		} else {
			fmt.Printf("  -> %s\n", r.Status)
		}

		if i < len(targets)-1 {
			time.Sleep(500 * time.Millisecond)
		}
	}

	duration := time.Since(start)

	fmt.Println()
	fmt.Println("========== TARAMA BITTI ==========")

	saveJSON(results)
	saveLog(results)

	success := 0
	timeout := 0
	errCount := 0
	for _, r := range results {
		if r.Status == "SUCCESS" {
			success++
		} else if r.Status == "TIMEOUT" {
			timeout++
		} else {
			errCount++
		}
	}

	fmt.Println()
	fmt.Println("OZET:")
	fmt.Println("  Toplam:", len(results))
	fmt.Println("  Basarili:", success)
	fmt.Println("  Timeout:", timeout)
	fmt.Println("  Hata:", errCount)
	fmt.Println("  Screenshot:", ssCount)
	fmt.Println("  Sure:", duration.Round(time.Second))
}

func connectTor() error {
	ports := []string{"127.0.0.1:9150", "127.0.0.1:9050"}

	for _, p := range ports {
		d, err := proxy.SOCKS5("tcp", p, nil, proxy.Direct)
		if err != nil {
			continue
		}

		conn, err := d.Dial("tcp", "check.torproject.org:443")
		if err != nil {
			continue
		}
		conn.Close()

		t := &http.Transport{Dial: d.Dial}
		client = &http.Client{Transport: t, Timeout: 60 * time.Second}
		proxyAddr = p
		return nil
	}

	return fmt.Errorf("tor baglantisi kurulamadi")
}

func loadTargets(file string) ([]Target, error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	targets := []Target{}
	scanner := bufio.NewScanner(f)
	var current *Target

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") || line == "targets:" {
			continue
		}

		if strings.HasPrefix(line, "- url:") {
			if current != nil && current.URL != "" {
				targets = append(targets, *current)
			}
			u := strings.TrimPrefix(line, "- url:")
			u = strings.TrimSpace(u)
			u = strings.Trim(u, "\"'")
			current = &Target{URL: u}
		} else if strings.HasPrefix(line, "description:") && current != nil {
			d := strings.TrimPrefix(line, "description:")
			d = strings.TrimSpace(d)
			d = strings.Trim(d, "\"'")
			current.Description = d
		} else if strings.HasPrefix(line, "-") {
			if current != nil && current.URL != "" {
				targets = append(targets, *current)
			}
			u := strings.TrimPrefix(line, "-")
			u = strings.TrimSpace(u)
			u = strings.Trim(u, "\"'")
			if u != "" {
				current = &Target{URL: u}
			}
		}
	}

	if current != nil && current.URL != "" {
		targets = append(targets, *current)
	}

	return targets, nil
}

func scanSite(t Target) Result {
	start := time.Now()
	r := Result{URL: t.URL, Time: start}

	req, _ := http.NewRequest("GET", t.URL, nil)
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; rv:102.0) Gecko/20100101 Firefox/102.0")

	resp, err := client.Do(req)
	r.Duration = time.Since(start)

	if err != nil {
		if strings.Contains(err.Error(), "timeout") {
			r.Status = "TIMEOUT"
		} else {
			r.Status = "ERROR"
		}
		r.Error = err.Error()
		return r
	}
	defer resp.Body.Close()

	r.StatusCode = resp.StatusCode

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		r.Status = "ERROR"
		r.Error = err.Error()
		return r
	}

	r.Size = len(body)
	r.Status = "SUCCESS"
	r.Title = getTitle(string(body))

	return r
}

func getTitle(html string) string {
	lower := strings.ToLower(html)
	start := strings.Index(lower, "<title>")
	if start == -1 {
		return ""
	}
	start += 7
	end := strings.Index(lower[start:], "</title>")
	if end == -1 {
		return ""
	}
	title := strings.TrimSpace(html[start : start+end])
	if len(title) > 50 {
		title = title[:50] + "..."
	}
	return title
}

func makeFolder(rawURL string) string {
	parsed, _ := url.Parse(rawURL)
	domain := parsed.Hostname()
	domain = strings.ReplaceAll(domain, ".", "_")
	if len(domain) > 50 {
		domain = domain[:50]
	}
	folder := filepath.Join("output", domain)
	os.MkdirAll(folder, 0755)
	return folder
}

func saveHTML(folder string, content []byte) {
	ts := time.Now().Format("20060102_150405")
	file := filepath.Join(folder, ts+"_page.html")
	os.WriteFile(file, content, 0644)
}

func saveJSON(results []Result) {
	data, _ := json.MarshalIndent(results, "", "  ")
	os.WriteFile("output/results.json", data, 0644)
	fmt.Println("JSON raporu: output/results.json")
}

func saveLog(results []Result) {
	f, _ := os.Create("logs/report.log")
	defer f.Close()

	fmt.Fprintf(f, "=== TOR SCRAPER RAPORU ===\n")
	fmt.Fprintf(f, "Tarih: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Fprintf(f, "Toplam: %d\n\n", len(results))

	for i, r := range results {
		fmt.Fprintf(f, "%d. %s -> %s\n", i+1, r.URL, r.Status)
		if r.Title != "" {
			fmt.Fprintf(f, "   Baslik: %s\n", r.Title)
		}
		if r.Error != "" {
			fmt.Fprintf(f, "   Hata: %s\n", r.Error)
		}
		fmt.Fprintf(f, "\n")
	}

	fmt.Println("Log raporu: logs/report.log")
}

func takeScreenshot(targetURL string, folder string) (string, error) {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ProxyServer("socks5://"+proxyAddr),
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("ignore-certificate-errors", true),
		chromedp.WindowSize(1920, 1080),
	)

	allocCtx, cancel := chromedp.NewExecAllocator(context.Background(), opts...)
	defer cancel()

	ctx, cancel := chromedp.NewContext(allocCtx)
	defer cancel()

	ctx, cancel = context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	var buf []byte
	err := chromedp.Run(ctx,
		chromedp.Navigate(targetURL),
		chromedp.Sleep(3*time.Second),
		chromedp.FullScreenshot(&buf, 90),
	)

	if err != nil {
		return "", err
	}

	ts := time.Now().Format("20060102_150405")
	fileName := ts + "_screenshot.png"
	filePath := filepath.Join(folder, fileName)

	os.WriteFile(filePath, buf, 0644)

	return fileName, nil
}
