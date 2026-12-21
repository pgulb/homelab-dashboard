package main

import (
	"fmt"
	"html"
	"log"
	"net/http"
	"os"
	"strings"
	"time"

	yaml "github.com/goccy/go-yaml"
)

type Entry struct {
	Name string
	Lan  string
	Vpn  string
}

type Config struct {
	Entries []Entry
}

func getConfig() Config {
	confFile := os.Getenv("DASHBOARD_CONFIG")
	if confFile == "" {
		confFile = "./config.yml"
	}
	conf, err := os.ReadFile(confFile)
	if err != nil {
		log.Fatal(err)
	}
	var config Config
	if err := yaml.Unmarshal(conf, &config); err != nil {
		log.Fatal(err)
	}
	log.Printf("%#v", config)
	return config
}

func exitAfterWhile() {
	time.Sleep(time.Millisecond)
	os.Exit(0)
}

func renderLink(label, url string) string {
	if strings.TrimSpace(url) == "" {
		return fmt.Sprintf(
			`<div class="link link-empty" aria-label="%s unavailable"><span class="link-label">%s</span><span class="link-url">Not configured</span></div>`,
			html.EscapeString(label),
			html.EscapeString(label),
		)
	}

	escapedURL := html.EscapeString(url)
	escapedLabel := html.EscapeString(label)
	return fmt.Sprintf(
		`<a class="link" href="%s" target="_blank" rel="noopener noreferrer"><span class="link-label">%s</span><span class="link-url">%s</span></a>`,
		escapedURL,
		escapedLabel,
		escapedURL,
	)
}

func main() {
	log.Println("Starting dashboard...")
	config := getConfig()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		var b strings.Builder
		b.WriteString(`<!doctype html>
<html lang="en">
<head>
	<meta charset="utf-8">
	<meta name="viewport" content="width=device-width, initial-scale=1">
	<title>Homelab Dashboard</title>
	<style>
		:root {
			color-scheme: dark;
			--bg: #120b1f;
			--bg-glow: #2a1452;
			--surface: #1b132b;
			--surface-2: #231737;
			--border: #3f2a66;
			--border-strong: #7c5cff;
			--text: #f3edff;
			--muted: #c8b7e6;
			--accent: #8b5cf6;
			--accent-2: #a78bfa;
			--accent-soft: rgba(139, 92, 246, 0.16);
			--shadow: 0 12px 30px rgba(0, 0, 0, 0.35);
			--radius: 16px;
		}

		* {
			box-sizing: border-box;
		}

		html, body {
			margin: 0;
			min-height: 100%;
		}

		body {
			font-family: Inter, ui-sans-serif, system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", sans-serif;
			background:
				radial-gradient(900px 500px at 10% -10%, rgba(139, 92, 246, 0.28), transparent 60%),
				radial-gradient(700px 400px at 100% 0%, rgba(167, 139, 250, 0.16), transparent 55%),
				linear-gradient(180deg, #160d26 0%, var(--bg) 100%);
			color: var(--text);
			line-height: 1.4;
			padding: 20px 16px 32px;
		}

		.page {
			width: min(1100px, 100%);
			margin: 0 auto;
		}

		.header {
			padding: 8px 4px 20px;
		}

		.eyebrow {
			margin: 0 0 8px;
			font-size: 0.8rem;
			font-weight: 700;
			letter-spacing: 0.12em;
			text-transform: uppercase;
			color: var(--accent-2);
		}

		h1 {
			margin: 0;
			font-size: clamp(1.8rem, 6vw, 3rem);
			line-height: 1.1;
			letter-spacing: -0.02em;
		}

		.subtitle {
			margin: 10px 0 0;
			color: var(--muted);
			font-size: 0.98rem;
			max-width: 42rem;
		}

		.cards {
			display: grid;
			grid-template-columns: 1fr;
			gap: 14px;
		}

		.card {
			background: linear-gradient(180deg, rgba(255,255,255,0.02), rgba(255,255,255,0)), var(--surface);
			border: 1px solid var(--border);
			border-radius: var(--radius);
			padding: 16px;
			box-shadow: var(--shadow);
		}

		.card-top {
			display: flex;
			align-items: flex-start;
			justify-content: space-between;
			gap: 12px;
			margin-bottom: 14px;
		}

		.service-name {
			margin: 0;
			font-size: 1.1rem;
			font-weight: 700;
			line-height: 1.25;
			word-break: break-word;
		}

		.badge {
			flex: 0 0 auto;
			padding: 5px 10px;
			border-radius: 999px;
			background: var(--accent-soft);
			color: #d9ccff;
			border: 1px solid rgba(167, 139, 250, 0.25);
			font-size: 0.72rem;
			font-weight: 700;
			letter-spacing: 0.04em;
			text-transform: uppercase;
		}

		.links {
			display: grid;
			grid-template-columns: 1fr;
			gap: 10px;
		}

		.link {
			display: flex;
			flex-direction: column;
			align-items: flex-start;
			gap: 4px;
			min-width: 0;
			padding: 12px 14px;
			border-radius: 12px;
			border: 1px solid #4a3478;
			background: var(--surface-2);
			color: var(--text);
			text-decoration: none;
			transition: background-color 140ms ease, border-color 140ms ease, transform 140ms ease, box-shadow 140ms ease;
		}

		.link:hover {
			background: #2b1a45;
			border-color: var(--accent-2);
			transform: translateY(-1px);
			box-shadow: 0 0 0 1px rgba(167, 139, 250, 0.25);
		}

		.link:focus-visible {
			outline: 2px solid #d8caff;
			outline-offset: 2px;
			border-color: var(--accent-2);
		}

		.link-empty {
			opacity: 0.72;
			border-style: dashed;
		}

		.link-label {
			font-size: 0.74rem;
			font-weight: 800;
			letter-spacing: 0.1em;
			text-transform: uppercase;
			color: var(--accent-2);
		}

		.link-url {
			width: 100%;
			font-size: 0.92rem;
			color: var(--text);
			overflow-wrap: anywhere;
			word-break: break-word;
		}

		.footer {
			margin-top: 18px;
			padding: 0 4px;
			color: #b7a6d8;
			font-size: 0.82rem;
			display: flex;
			flex-direction: column;
			gap: 14px;
			align-items: flex-start;
		}

		.footer-note {
			margin: 0;
		}

		.footer code {
			color: #ddd1ff;
			background: rgba(255,255,255,0.06);
			padding: 2px 6px;
			border-radius: 6px;
		}

		.reload-form {
			width: 100%;
			margin: 0;
		}

		.reload-btn {
			appearance: none;
			border: 1px solid #6d4bb3;
			background: linear-gradient(180deg, #2a1848 0%, #21123a 100%);
			color: var(--text);
			padding: 12px 16px;
			border-radius: 12px;
			font: inherit;
			font-size: 0.9rem;
			font-weight: 700;
			cursor: pointer;
			width: 100%;
			box-shadow: 0 6px 16px rgba(0, 0, 0, 0.2);
			transition: background-color 140ms ease, border-color 140ms ease, transform 140ms ease, box-shadow 140ms ease;
		}

		.reload-btn:hover {
			border-color: var(--accent-2);
			background: linear-gradient(180deg, #352058 0%, #291545 100%);
			transform: translateY(-1px);
			box-shadow: 0 0 0 1px rgba(167, 139, 250, 0.2), 0 10px 20px rgba(0, 0, 0, 0.24);
		}

		.reload-btn:focus-visible {
			outline: 2px solid #d8caff;
			outline-offset: 2px;
		}

		.reload-btn:active {
			transform: translateY(0);
		}

		@media (min-width: 700px) {
			body {
				padding: 32px 24px 40px;
			}

			.header {
				padding: 12px 4px 28px;
			}

			.cards {
				grid-template-columns: repeat(2, minmax(0, 1fr));
				gap: 18px;
			}

			.card {
				padding: 18px;
			}

			.links {
				grid-template-columns: repeat(2, minmax(0, 1fr));
			}

			.reload-form {
				width: auto;
			}

			.reload-btn {
				width: auto;
				min-width: 180px;
			}
		}

		@media (min-width: 1100px) {
			.cards {
				grid-template-columns: repeat(3, minmax(0, 1fr));
			}
		}

		@media (prefers-reduced-motion: reduce) {
			* {
				transition: none !important;
			}
		}
	</style>
</head>
<body>
	<main class="page">
		<header class="header">
			<p class="eyebrow">Self-hosted services</p>
			<h1>Homelab Dashboard</h1>
			<p class="subtitle">Quick access to your local and VPN endpoints.</p>
		</header>
		<section class="cards" aria-label="Services">
`)

		for _, v := range config.Entries {
			name := strings.TrimSpace(v.Name)
			if name == "" {
				name = "Unnamed service"
			}
			fmt.Fprintf(&b, `			<article class="card">
				<div class="card-top">
					<h2 class="service-name">%s</h2>
					<span class="badge">Service</span>
				</div>
				<div class="links">
					%s
					%s
				</div>
			</article>
`, html.EscapeString(name), renderLink("LAN", v.Lan), renderLink("VPN", v.Vpn))
		}

		b.WriteString(`		</section>
		<footer class="footer">
			<p class="footer-note">Config loaded at startup. Use reload to restart and pick up changes.</p>
			<form class="reload-form" action="/reload" method="get">
				<button class="reload-btn" type="submit">Reload config</button>
			</form>
		</footer>
	</main>
</body>
</html>`)

		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, err := w.Write([]byte(b.String()))
		if err != nil {
			log.Println(err)
		}
	})
	http.HandleFunc("/reload", func(w http.ResponseWriter, r *http.Request) {
		log.Println("Will exit now!")
		_, err := w.Write([]byte("restarting"))
		if err != nil {
			log.Println(err)
		}
		go exitAfterWhile() // this allows writing response and then exitting
	})

	s := &http.Server{
		Addr:         ":9091",
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 5 * time.Second,
	}
	log.Fatal(s.ListenAndServe())
}
