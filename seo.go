package main

import (
	"encoding/json"
	"fmt"
	"html"
	"html/template"
	"regexp"
	"strings"
)

// Données structurées (JSON-LD) : des blocs de données, pas des scripts exécutables (type application/ld+json,
// ni lus par la CSP ni exécutés). Seulement ce qui est exact : l'éditeur, le site, le fil d'Ariane et, sur la page
// FAQ, les questions et réponses réellement affichées. Pas de MobileApplication tant que l'application n'est
// publiée dans aucun magasin (un balisage d'application sans offre ni note n'est pas exploitable et serait trompeur).

var (
	faqItemRe = regexp.MustCompile(`(?s)<details class="faq"[^>]*>\s*<summary>(.*?)</summary>\s*<div class="rep">(.*?)</div>\s*</details>`)
	htmlTagRe = regexp.MustCompile(`(?s)<[^>]+>`)
	blanksRe  = regexp.MustCompile(`\s+`)
)

func plainText(fragment string) string {
	return strings.TrimSpace(blanksRe.ReplaceAllString(html.UnescapeString(htmlTagRe.ReplaceAllString(fragment, " ")), " "))
}

// structuredData rend le JSON-LD d'une page (jamais pour les archives ni la 404).
func (s *Site) structuredData(lang string, p pageDef, v view, body string) (template.JS, error) {
	base := s.cfg.Get("url_site")
	org := map[string]any{
		"@type": "Organization", "@id": base + "/#organization", "name": "ProximaS", "url": base + "/",
		"logo": base + "/static/img/icone-180.png", "email": s.cfg.Get("contact_email"),
	}
	var graph []any
	if p.id == "home" {
		graph = append(graph, org, map[string]any{
			"@type": "WebSite", "@id": base + "/#website-" + lang, "url": base + p.paths[lang], "name": "ProximaS",
			"description": v.Description, "inLanguage": lang, "publisher": map[string]any{"@id": base + "/#organization"},
		})
	} else {
		home, _ := pageByID("home")
		label, err := s.text(lang, "nav."+p.id)
		if err != nil {
			label = v.Title
		}
		graph = append(graph, map[string]any{
			"@type": "BreadcrumbList",
			"itemListElement": []any{
				map[string]any{"@type": "ListItem", "position": 1, "name": "ProximaS", "item": base + home.paths[lang]},
				map[string]any{"@type": "ListItem", "position": 2, "name": label, "item": base + p.paths[lang]},
			},
		})
	}
	if p.id == "faq" {
		var qa []any
		for _, m := range faqItemRe.FindAllStringSubmatch(body, -1) {
			qa = append(qa, map[string]any{"@type": "Question", "name": plainText(m[1]),
				"acceptedAnswer": map[string]any{"@type": "Answer", "text": plainText(m[2])}})
		}
		if len(qa) == 0 {
			return "", fmt.Errorf("page FAQ sans question détectée")
		}
		graph = append(graph, map[string]any{"@type": "FAQPage", "inLanguage": lang, "mainEntity": qa})
	}
	out, err := json.Marshal(map[string]any{"@context": "https://schema.org", "@graph": graph})
	return template.JS(out), err
}
