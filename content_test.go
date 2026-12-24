package main

import (
	"html"
	"io/fs"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"
)

// load : le site.conf réel, avec des valeurs changées.
func load(t *testing.T, change map[string]string) *Config {
	t.Helper()
	c, err := embeddedConfig()
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range change {
		c.values[k] = v
	}
	// La connexion externe exige le build 4 : un essai « build 4 non distribué » reste valable quel que soit site.conf.
	if _, asked := change["connexion_google_apple"]; !asked && c.values["build4_distribue"] == "non" {
		c.values["connexion_google_apple"] = "non"
	}
	// Même règle pour le build 5, qui exige le build 4.
	if _, asked := change["build5_distribue"]; !asked && c.values["build4_distribue"] == "non" {
		c.values["build5_distribue"] = "non"
	}
	// Et pour le build 6, qui exige le build 5.
	if _, asked := change["build6_distribue"]; !asked && c.values["build5_distribue"] == "non" {
		c.values["build6_distribue"] = "non"
	}
	// Et pour le build 7, qui exige le build 6.
	if _, asked := change["build7_distribue"]; !asked && c.values["build6_distribue"] == "non" {
		c.values["build7_distribue"] = "non"
	}
	// Et pour le build 8, qui exige le build 7.
	if _, asked := change["build8_distribue"]; !asked && c.values["build7_distribue"] == "non" {
		c.values["build8_distribue"] = "non"
	}
	if err := c.validate(); err != nil {
		t.Fatal(err)
	}
	return c
}

// variants : états de site.conf sous lesquels les deux langues doivent rester synchrones.
func variants(t *testing.T) map[string]*Config {
	t.Helper()
	empty := map[string]string{}
	full := map[string]string{}
	for _, f := range fields {
		switch f.kind {
		case toggle:
			empty[f.key] = "non"
			full[f.key] = "oui"
		default:
			empty[f.key] = ""
			full[f.key] = "valeur fictive"
		}
	}
	for _, m := range []map[string]string{empty, full} {
		m["url_site"] = "https://proximas.be"
		m["date_textes"] = "2026-11-26"
		m["contact_email"] = "contact@proximas.be"
	}
	for _, k := range []string{"lien_groupe_google", "lien_test_play", "lien_testflight", "lien_version_web", "suppression_web_url"} {
		full[k] = "https://exemple.invalid/" + k
	}
	dpoNone := map[string]string{"dpo": "aucun", "lot5_serveur_deploye": "oui"}
	lot7 := map[string]string{"lot7_serveur_deploye": "oui", "photos_privees": "non"}
	photos := map[string]string{"lot7_serveur_deploye": "oui", "photos_privees": "oui"}
	return map[string]*Config{
		"actuel":             load(t, nil),
		"tout vide":          load(t, empty),
		"tout rempli":        load(t, full),
		"lot 5, sans dpo":    load(t, dpoNone),
		"lot 7, sans photos": load(t, lot7),
		"lot 7, photos":      load(t, photos),
		"lot 8":              load(t, map[string]string{"lot8_serveur_deploye": "oui"}),
		"build 3 distribué":  load(t, map[string]string{"build3_distribue": "oui"}),
		"build 4 distribué":  load(t, map[string]string{"build4_distribue": "oui", "connexion_google_apple": "non"}),
		"build 5 distribué":  load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui"}),
		"build 6 distribué":  load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build6_distribue": "oui"}),
		"build 7 distribué":  load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build6_distribue": "oui", "build7_distribue": "oui"}),
		"connexion ouverte":  load(t, map[string]string{"build4_distribue": "oui", "connexion_google_apple": "oui"}),
	}
}

func build(t *testing.T, c *Config) *Site {
	t.Helper()
	s, err := BuildSite(embedded, c)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func htmlOf(t *testing.T, s *Site, lang, id string) string {
	t.Helper()
	if id == notFoundID {
		return string(s.notFound[lang].body)
	}
	p, ok := pageByID(id)
	if !ok {
		t.Fatalf("page inconnue : %s", id)
	}
	return string(s.pages[p.paths[lang]].body)
}

func allIDs() []string {
	ids := []string{notFoundID}
	for _, p := range pageDefs {
		ids = append(ids, p.id)
	}
	return ids
}

func TestEveryPageExistsInEveryLanguage(t *testing.T) {
	var want []string
	for _, id := range allIDs() {
		want = append(want, id+".html")
	}
	sort.Strings(want)
	for _, lang := range languages {
		entries, err := fs.ReadDir(embedded, "content/"+lang)
		if err != nil {
			t.Fatal(err)
		}
		var got []string
		for _, e := range entries {
			got = append(got, e.Name())
			b, err := fs.ReadFile(embedded, "content/"+lang+"/"+e.Name())
			if err != nil || len(strings.TrimSpace(string(b))) == 0 {
				t.Errorf("content/%s/%s est vide", lang, e.Name())
			}
		}
		if !slices.Equal(got, want) {
			t.Errorf("content/%s : %v, attendu %v", lang, got, want)
		}
		for _, p := range pageDefs {
			if p.paths[lang] == "" {
				t.Errorf("page %s sans adresse en %s", p.id, lang)
			}
		}
	}
}

func TestEveryInterfaceTextIsUsed(t *testing.T) {
	s := build(t, variants(t)["actuel"])
	layout, _ := fs.ReadFile(embedded, "content/layout.html")
	src := string(layout)
	for _, lang := range languages {
		for _, id := range allIDs() {
			b, _ := fs.ReadFile(embedded, "content/"+lang+"/"+id+".html")
			src += string(b)
		}
	}
	for key := range s.ui {
		if strings.HasPrefix(key, "nav.") || strings.HasPrefix(key, "page.") {
			continue
		}
		if !strings.Contains(src, `t "`+key+`"`) {
			t.Errorf("texte jamais utilisé dans content/ui.json : %s", key)
		}
	}
}

var (
	mainRe    = regexp.MustCompile(`(?s)<main\b[^>]*>(.*)</main>`)
	tagRe     = regexp.MustCompile(`<(/?[a-zA-Z][a-zA-Z0-9]*)([^>]*)>`)
	idRe      = regexp.MustCompile(`\sid="([^"]*)"`)
	hrefRe    = regexp.MustCompile(`\shref="([^"]*)"`)
	numberRe  = regexp.MustCompile(`\d+`)
	stripRe   = regexp.MustCompile(`<[^>]*>`)
	sectionRe = regexp.MustCompile(`(?s)<section id="([^"]*)"[^>]*>(.*?)</section>`)
	commentRe = regexp.MustCompile(`(?s)<!--.*?-->`)
)

func mainOf(t *testing.T, page string) string {
	t.Helper()
	m := mainRe.FindStringSubmatch(page)
	if m == nil {
		t.Fatal("pas de balise <main>")
	}
	return m[1]
}

// normalizeLink rend comparables les liens des deux langues.
func normalizeLink(lang, href string) string {
	target, anchor, _ := strings.Cut(href, "#")
	for _, p := range pageDefs {
		if p.paths[lang] == target {
			return "page:" + p.id + "#" + anchor
		}
	}
	switch {
	case strings.HasPrefix(href, "#"):
		return href
	case strings.HasPrefix(href, "mailto:"):
		to, _, _ := strings.Cut(href, "?")
		return to
	case strings.HasPrefix(href, "/static/"):
		return href
	case strings.HasPrefix(href, "https://"):
		return "externe"
	}
	return "INCONNU " + href
}

// skeleton : suite des balises, identifiants et destinations. Un paragraphe, un élément de liste ou une
// section ajouté dans une seule langue la fait diverger.
func skeleton(lang, fragment string) []string {
	var out []string
	for _, m := range tagRe.FindAllStringSubmatch(fragment, -1) {
		line := m[1]
		if id := idRe.FindStringSubmatch(m[2]); id != nil {
			line += " id=" + id[1]
		}
		if h := hrefRe.FindStringSubmatch(m[2]); h != nil {
			line += " " + normalizeLink(lang, h[1])
		}
		if strings.Contains(m[2], `class="manque"`) {
			line += " champ-manquant"
		}
		// L'attribut lang du slogan anglais n'a de sens que sur la page française.
		out = append(out, line)
	}
	return out
}

// numbers : les nombres (durées, limites, articles) de chaque section doivent être les mêmes.
func numbers(fragment string) map[string]string {
	out := map[string]string{}
	for _, m := range sectionRe.FindAllStringSubmatch(fragment, -1) {
		text := html.UnescapeString(stripRe.ReplaceAllString(m[2], " "))
		n := numberRe.FindAllString(text, -1)
		sort.Strings(n)
		out[m[1]] = strings.Join(n, " ")
	}
	return out
}

func TestLanguagesStaySynchronized(t *testing.T) {
	for name, c := range variants(t) {
		s := build(t, c)
		for _, id := range allIDs() {
			ref := mainOf(t, htmlOf(t, s, languages[0], id))
			for _, lang := range languages[1:] {
				got := mainOf(t, htmlOf(t, s, lang, id))
				a, b := skeleton(languages[0], ref), skeleton(lang, got)
				for i := 0; i < max(len(a), len(b)); i++ {
					x, y := "(fin)", "(fin)"
					if i < len(a) {
						x = a[i]
					}
					if i < len(b) {
						y = b[i]
					}
					if x != y {
						t.Errorf("[%s] page %s : structure différente à la balise %d : %s « %s », %s « %s »",
							name, id, i+1, languages[0], x, lang, y)
						break
					}
				}
				na, nb := numbers(ref), numbers(got)
				for sec, v := range na {
					if nb[sec] != v {
						t.Errorf("[%s] page %s, section %s : nombres différents : %s « %s », %s « %s »",
							name, id, sec, languages[0], v, lang, nb[sec])
					}
				}
			}
		}
	}
}

var scriptRe = regexp.MustCompile(`(?i)<script[^>]*>`)

func TestPagesAreSoundAndSelfContained(t *testing.T) {
	external := regexp.MustCompile(`(?i)(<iframe|<form|<object|<embed|\sstyle="|\son[a-z]+="|\ssrc="(https?:)?//|\ssrcset="(https?:)?//|<link rel="(stylesheet|icon|preload|preconnect|dns-prefetch)[^>]*href="(https?:)?//)`)
	imgRe := regexp.MustCompile(`<img\b[^>]*>`)
	srcRe := regexp.MustCompile(`\s(?:src|href)="(/static/[^"?]*)`)
	for name, c := range variants(t) {
		s := build(t, c)
		ids := map[string]map[string]bool{}
		for path, r := range s.pages {
			if !strings.HasPrefix(r.ctype, "text/html") {
				continue
			}
			ids[path] = map[string]bool{}
			for _, m := range idRe.FindAllStringSubmatch(string(r.body), -1) {
				if ids[path][m[1]] {
					t.Errorf("[%s] %s : identifiant « %s » en double", name, path, m[1])
				}
				ids[path][m[1]] = true
			}
		}
		for _, lang := range languages {
			for _, id := range allIDs() {
				page := htmlOf(t, s, lang, id)
				where := "[" + name + "] " + lang + "/" + id
				if !strings.Contains(page, `<html lang="`+lang+`">`) {
					t.Errorf("%s : attribut lang", where)
				}
				if n := strings.Count(page, "<h1"); n != 1 {
					t.Errorf("%s : %d titres h1", where, n)
				}
				for _, tag := range scriptRe.FindAllString(page, -1) {
					if tag != `<script type="application/ld+json">` {
						t.Errorf("%s : script exécutable interdit : %s", where, tag)
					}
				}
				if m := external.FindString(page); m != "" {
					t.Errorf("%s : contenu interdit par la CSP ou ressource externe : %s", where, m)
				}
				if !strings.Contains(page, "<!--email_off-->") || !strings.Contains(page, "<!--/email_off-->") {
					t.Errorf("%s : protection contre la réécriture des e-mails absente", where)
				}
				if strings.Contains(commentRe.ReplaceAllString(page, ""), "ZgotmplZ") || strings.Contains(page, "<no value>") {
					t.Errorf("%s : valeur de gabarit rejetée", where)
				}
				for _, img := range imgRe.FindAllString(page, -1) {
					if !strings.Contains(img, " alt=") || !strings.Contains(img, " width=") {
						t.Errorf("%s : image sans alt ou sans dimensions : %s", where, img)
					}
				}
				for _, m := range srcRe.FindAllStringSubmatch(page, -1) {
					if s.pages[m[1]] == nil {
						t.Errorf("%s : fichier absent : %s", where, m[1])
					}
				}
				self := ""
				if p, ok := pageByID(id); ok {
					self = p.paths[lang]
				}
				for _, m := range hrefRe.FindAllStringSubmatch(page, -1) {
					href := m[1]
					if strings.HasPrefix(href, "https://") || strings.HasPrefix(href, "mailto:") || strings.HasPrefix(href, "/static/") {
						continue
					}
					target, anchor, _ := strings.Cut(href, "#")
					if target == "" {
						target = self
					}
					if href == "#contenu" {
						continue
					}
					known, ok := ids[target]
					if !ok || (anchor != "" && !known[anchor]) {
						t.Errorf("%s : lien interne cassé : %s", where, href)
					}
				}
				draft := strings.Contains(page, `class="langnote"`)
				p, _ := pageByID(id)
				if draft != p.legal {
					t.Errorf("%s : note de langue = %v", where, draft)
				}
			}
		}
		css := string(s.pages["/static/style.css"].body)
		if strings.Contains(css, "http://") || strings.Contains(css, "https://") || strings.Contains(css, "@import") {
			t.Error("style.css charge une ressource externe")
		}
	}
}

func TestMissingFieldsAreShownNeverInvented(t *testing.T) {
	v := variants(t)
	empty := build(t, v["tout vide"])
	for _, lang := range languages {
		page := htmlOf(t, empty, lang, "legal")
		if n := strings.Count(page, missingMark[lang]); n < 8 {
			t.Errorf("%s : %d champs signalés manquants sur les mentions légales", lang, n)
		}
		for other, mark := range missingMark {
			if other != lang && strings.Contains(page, mark) {
				t.Errorf("%s : marqueur de l'autre langue (%s)", lang, mark)
			}
		}
	}
	full := build(t, v["tout rempli"])
	for _, lang := range languages {
		for _, id := range allIDs() {
			if strings.Contains(htmlOf(t, full, lang, id), `class="manque"`) {
				t.Errorf("%s/%s : champ affiché manquant alors que tout est rempli", lang, id)
			}
		}
	}
}

func TestTextsFollowConfiguration(t *testing.T) {
	v := variants(t)
	off, on := build(t, v["tout vide"]), build(t, v["tout rempli"])
	check := func(s *Site, lang, id, needle string, want bool) {
		t.Helper()
		if got := strings.Contains(htmlOf(t, s, lang, id), needle); got != want {
			t.Errorf("%s/%s : présence de « %s » = %v, attendu %v", lang, id, needle, got, want)
		}
	}
	const web = "https://exemple.invalid/suppression_web_url"
	check(off, "fr", "deletion", web, false)
	check(off, "fr", "deletion", "14 jours", false)
	check(off, "fr", "deletion", "mailto:contact@proximas.be", true)
	check(off, "en", "deletion", "14 days", false)
	check(on, "fr", "deletion", web, true)
	check(on, "en", "deletion", web, true)
	check(on, "fr", "deletion", "14 jours", true)
	check(on, "fr", "deletion", "mailto:contact@proximas.be", true)
	check(off, "fr", "home", "Bêta fermée", true)
	check(on, "fr", "home", `class="btn" href="/devenir-testeur"`, true)
	check(on, "en", "home", `class="btn" href="/en/become-a-tester"`, true)
	check(off, "fr", "home", `class="btn" href="/devenir-testeur"`, false)
	check(off, "en", "home", `class="btn" href="/en/become-a-tester"`, false)
	// Sans lien : aucun bouton vide ni lien mort, seulement l'adresse de contact.
	for _, lang := range languages {
		check(off, lang, "tester", `class="btn"`, false)
		check(off, lang, "tester", `class="etapes"`, false)
		check(off, lang, "tester", "mailto:contact@proximas.be", true)
		check(off, lang, "tester", "18", true)
		check(off, lang, "privacy", `id="test"`, false)
		check(on, lang, "privacy", `id="test"`, true)
		check(on, lang, "tester", "https://exemple.invalid/lien_testflight", true)
		// Les deux étapes Android, dans l'ordre.
		page := htmlOf(t, on, lang, "tester")
		group := strings.Index(page, "https://exemple.invalid/lien_groupe_google")
		play := strings.Index(page, "https://exemple.invalid/lien_test_play")
		if group < 0 || play < group {
			t.Errorf("%s : étapes Android absentes ou dans le désordre (%d, %d)", lang, group, play)
		}
	}
	// Une seule des deux adresses Android : les étapes ne s'affichent pas à moitié.
	for _, key := range []string{"lien_groupe_google", "lien_test_play"} {
		s := build(t, load(t, map[string]string{key: "", "lien_testflight": ""}))
		check(s, "fr", "tester", `class="etapes"`, false)
		check(s, "en", "tester", `class="etapes"`, false)
	}
	// Le lien TestFlight est imposé ici : le vider dans site.conf (build expiré) ne doit pas faire échouer les essais.
	now := build(t, load(t, map[string]string{"lien_testflight": "https://testflight.apple.com/join/uDA28CcG"}))
	for _, lang := range languages {
		check(now, lang, "tester", `href="https://groups.google.com/g/proximas-testeurs"`, true)
		check(now, lang, "tester", `href="https://play.google.com/apps/testing/com.eliajin.proximas"`, true)
		// iPhone : lien TestFlight public, sur la seule page des testeurs.
		check(now, lang, "tester", `href="https://testflight.apple.com/join/uDA28CcG"`, true)
		check(now, lang, "privacy", `id="testflight"`, true)
		check(off, lang, "privacy", `id="testflight"`, false)
		check(on, lang, "privacy", `id="testflight"`, true)
	}
	// Avec le lien, plus aucune page en vigueur ne dit l'iPhone absent (les archives sont figées).
	for _, id := range []string{"home", "tester", "privacy", "safety", "contact", "deletion", "legal", "terms"} {
		for _, gone := range []string{"Android seulement pour l'instant", "iPhone n'est pas encore proposée", "qui n'est pas encore proposée"} {
			check(now, "fr", id, gone, false)
		}
		for _, gone := range []string{"Android only for now", "on Android only for now", "iPhone version is not offered", "which is not offered yet"} {
			check(now, "en", id, gone, false)
		}
	}
	check(off, "fr", "privacy", "ne sont pas relus automatiquement", true)
	check(on, "fr", "privacy", "ne sont pas relus automatiquement", false)
	check(off, "en", "home", "in French only", true)
	check(on, "en", "home", "in French only", false)
	// Build 3 : les textes sont toujours là, seule la mention « pas encore distribué » suit l'interrupteur.
	for _, id := range []string{"privacy", "safety", "contact"} {
		check(off, "fr", id, "pas encore distribué", true)
		check(off, "en", id, "not yet distributed", true)
		check(on, "fr", id, "pas encore distribué", false)
		check(on, "en", id, "not yet distributed", false)
	}
	for _, s := range []*Site{off, on} {
		check(s, "fr", "privacy", `id="statut"`, true)
		check(s, "fr", "privacy", `id="sans-lendemain"`, true)
		check(s, "en", "privacy", `id="liens-email"`, true)
	}
	// iPhone : sans lien TestFlight, rien n'annonce la version iPhone ; une fois un build distribué, le site dit
	// « Android seulement ». Avec un lien, la note disparaît.
	androidOnly := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "non", "lien_testflight": ""}))
	android4 := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "non", "lien_testflight": ""}))
	both := build(t, load(t, map[string]string{"build3_distribue": "oui", "lien_testflight": "https://exemple.invalid/tf"}))
	notYet := build(t, load(t, map[string]string{"build3_distribue": "non", "build4_distribue": "non", "lien_testflight": ""}))
	for lang, w := range map[string][5]string{
		"fr": {"et sur iPhone", "iPhone n'est pas encore proposée", "l'application est distribuée aux testeurs sur Android", "l'application est distribuée aux testeurs sur Android", "pas encore proposée"},
		"en": {"Android and iPhone", "iPhone version is not offered", "the app is distributed to testers on Android", "the app is distributed to testers on Android", "not offered"},
	} {
		for _, s := range []*Site{androidOnly, android4, notYet} {
			check(s, lang, "home", w[0], false)
			check(s, lang, "home", w[1], true)
			check(s, lang, "tester", w[1], true)
			check(s, lang, "privacy", w[4], true)
			check(s, lang, "tester", "testflight.apple.com", false)
			check(s, lang, "privacy", `id="testflight"`, false)
			check(s, lang, "tester", "Google ou Apple", false)
			check(s, lang, "tester", "Google or Apple", false)
		}
		for _, id := range []string{"privacy", "safety"} {
			check(androidOnly, lang, id, `id="distribution"`, true)
			check(androidOnly, lang, id, w[2], true)
			check(android4, lang, id, w[3], true)
			check(notYet, lang, id, `id="distribution"`, false)
			check(both, lang, id, `id="distribution"`, false)
		}
		check(both, lang, "home", w[0], true)
		check(both, lang, "home", w[1], false)
		check(both, lang, "privacy", w[4], false)
	}
	check(androidOnly, "fr", "contact", "sur Android seulement", true)
	check(androidOnly, "en", "contact", "on Android only", true)
	check(both, "fr", "contact", "sur Android seulement", false)
	// « Qui peut m'aborder » : plus de durée à confirmer, et le message direct ne se dit plus refusé par ce réglage.
	for _, s := range []*Site{off, on} {
		check(s, "fr", "privacy", "à confirmer</dd>", false)
		check(s, "fr", "privacy", "reste à confirmer", false)
		check(s, "en", "privacy", "to be confirmed", false)
		check(s, "fr", "privacy", "s'appliquent, ainsi que", false)
		check(s, "fr", "privacy", "même si elle change ou coupe ensuite son réglage", true)
		check(s, "en", "privacy", "even if they later change or turn off their setting", true)
		check(s, "fr", "safety", "tant que cet envoi reste sans suite", true)
		check(s, "en", "safety", "while it remains without follow-up", true)
	}
	// Packs 1 à 7 : confidentialité et sécurité décrivent les traitements, quel que soit l'état de distribution.
	for _, s := range []*Site{off, on} {
		for _, lang := range languages {
			for _, anchor := range []string{"informations-profil", "coups-oeil", "choix-visibilite", "photo-verifiee",
				"messagerie", "sorties", "suivi-signalements", "telephone", "pays-risque", "voyage"} {
				check(s, lang, "privacy", `id="`+anchor+`"`, true)
			}
			for _, anchor := range []string{"charte", "photo-verifiee", "sorties", "pays-risque", "discretion"} {
				check(s, lang, "safety", `id="`+anchor+`"`, true)
			}
		}
	}
	// Archives : texte figé, sans les nouveautés, avec un renvoi vers la page actuelle.
	for lang, current := range map[string][2]string{"fr": {"/confidentialite", "/securite"}, "en": {"/en/privacy", "/en/safety"}} {
		check(now, lang, "privacy-v3", `id="pays-risque"`, false)
		check(now, lang, "privacy-v3", `href="`+current[0]+`"`, true)
		check(now, lang, "safety-v1", `id="pays-risque"`, false)
		check(now, lang, "safety-v1", `href="`+current[1]+`"`, true)
		check(now, lang, "privacy", `href="`+current[0]+`/version-3"`, true)
		check(now, lang, "safety", `href="`+current[1]+`/version-1"`, true)
	}
	// Build 4 : confidentialité et sécurité décrivent les traitements, quel que soit l'état de distribution.
	for _, s := range []*Site{off, on} {
		for _, lang := range languages {
			for _, anchor := range []string{"astres", "message-direct", "qui-m-aborde", "position-intime", "essais", "connexion", "ciel-proximite"} {
				check(s, lang, "privacy", `id="`+anchor+`"`, true)
			}
			for _, anchor := range []string{"aborder", "compte"} {
				check(s, lang, "safety", `id="`+anchor+`"`, true)
			}
		}
	}
	// Accueil : les nouveautés du build 4 ne sont annoncées qu'une fois le build distribué.
	build4 := build(t, load(t, map[string]string{"build4_distribue": "oui"}))
	before := build(t, load(t, map[string]string{"build4_distribue": "non"}))
	for lang, news := range map[string][]string{
		"fr": {"Allumer l'astre", "Écrire directement", "Qui peut m'aborder", "sa place dans la liste peut encore refléter", "Masquer mon statut"},
		"en": {"Light up their star", "Write directly", "Who can approach me", "their place in the list may still reflect", "Hide my status"},
	} {
		for _, needle := range news {
			check(before, lang, "home", needle, false)
			check(build4, lang, "home", needle, true)
		}
	}
	// Le dessin du ciel dépend de la version installée (ProximaS ed9ba80) : l'accueil ne promet aucune place au centre.
	for _, s := range []*Site{before, build4} {
		check(s, "fr", "home", "au centre", false)
		check(s, "en", "home", "in the centre", false)
		check(s, "fr", "privacy", "dépend de la version installée", true)
		check(s, "en", "privacy", "depends on the version installed", true)
	}
	check(before, "fr", "home", "Un signal, puis une conversation", true)
	check(before, "en", "home", "A signal, then a conversation", true)
	// Les conditions gardent la date de leur dernier changement.
	check(now, "fr", "terms", `datetime="2026-12-24"`, true)
	// L'outil de test « Voir tout le monde » est décrit dans la confidentialité (04/12), jamais mis en avant sur
	// l'accueil ni la page des testeurs.
	for _, s := range []*Site{off, on} {
		check(s, "fr", "privacy", "Voir tout le monde", true)
		check(s, "en", "privacy", "See everyone", true)
		check(s, "fr", "privacy", "fermé en production", true)
		check(s, "en", "privacy", "closed in production", true)
		// Les conversations nées de la dérogation restent ouvertes après sa fin.
		check(s, "fr", "privacy", "cette dérogation restent ouvertes", true)
		check(s, "en", "privacy", "born of this exception stay open", true)
		check(s, "fr", "privacy", "dérogation deviennent inaccessibles", false)
		check(s, "en", "privacy", "become inaccessible", false)
		// La paire de testeurs non compatibles n'est plus enregistrée (ProximaS, migration 0067).
		check(s, "fr", "privacy", "leur paire est enregistrée", false)
		check(s, "en", "privacy", "their pair is recorded", false)
		check(s, "fr", "terms", "restent ouvertes après sa fin", true)
		check(s, "en", "terms", "stay open after it ends", true)
		for _, id := range []string{"home", "tester"} {
			check(s, "fr", id, "Voir tout le monde", false)
			check(s, "en", id, "See everyone", false)
		}
	}
	for _, id := range []string{"privacy", "terms", "safety"} {
		check(off, "fr", id, "masquées temporairement", false)
		check(off, "en", id, "temporarily hidden", false)
		check(on, "fr", id, "masquées temporairement", true)
		check(on, "en", id, "temporarily hidden", true)
	}
}

// Connexion avec Google ou Apple : l'accueil ne la cite qu'une fois ouverte ; les autres pages la décrivent toujours,
// « quand l'application la propose » tant que le réglage est à « non ».
func TestExternalSignInFollowsConfiguration(t *testing.T) {
	closed := build(t, load(t, map[string]string{"build4_distribue": "non"}))
	distributed := build(t, load(t, map[string]string{"build4_distribue": "oui", "connexion_google_apple": "non"}))
	open := build(t, load(t, map[string]string{"build4_distribue": "oui", "connexion_google_apple": "oui"}))
	has := func(s *Site, lang, id, needle string, want bool) {
		t.Helper()
		if got := strings.Contains(htmlOf(t, s, lang, id), needle); got != want {
			t.Errorf("%s/%s : présence de « %s » = %v, attendu %v", lang, id, needle, got, want)
		}
	}
	for lang, w := range map[string]struct {
		home, reserve, pending string
	}{
		"fr": {"Google ou Apple", "propose", "pas encore distribué"},
		"en": {"Google or Apple", "the app offers", "not yet distributed"},
	} {
		for _, s := range []*Site{closed, distributed} {
			has(s, lang, "home", w.home, false)
			has(s, lang, "home", "connexion-externe", false)
		}
		has(open, lang, "home", w.home, true)
		has(open, lang, "home", "#connexion-externe", true)
		for _, s := range []*Site{closed, distributed, open} {
			has(s, lang, "privacy", `id="connexion-externe"`, true)
			has(s, lang, "deletion", `id="sans-mot-de-passe"`, true)
			for _, id := range []string{"safety", "contact", "deletion"} {
				has(s, lang, id, "#connexion-externe", true)
			}
		}
		// La réserve de chaque page, présente tant que le réglage est à « non ».
		reserves := map[string][]string{
			"fr": {"Seulement quand l'application la propose", "seulement quand l'application la propose", "seulement quand l'application propose cette connexion", "Quand l'application propose la connexion avec Google ou Apple"},
			"en": {"Only when the app offers it", "only when the app offers it", "only when the app offers this sign-in", "When the app offers sign-in with Google or Apple"},
		}[lang]
		for i, id := range []string{"privacy", "safety", "contact", "deletion"} {
			has(closed, lang, id, reserves[i], true)
			has(distributed, lang, id, reserves[i], true)
			has(open, lang, id, reserves[i], false)
		}
		// Chaque fournisseur s'ouvre à part, et Google n'est jamais proposé sur iPhone sans Apple.
		only := map[string]string{"fr": "Google n'est proposé que si Apple l'est aussi", "en": "Google is only offered if Apple is too"}[lang]
		for _, s := range []*Site{closed, open} {
			has(s, lang, "privacy", only, true)
		}
	}
	now := build(t, load(t, map[string]string{"date_textes": "2026-12-01"}))
	for lang, w := range map[string][3]string{
		"fr": {"/confidentialite", "/securite", "1er décembre 2026"},
		"en": {"/en/privacy", "/en/safety", "1 December 2026"},
	} {
		for id, current := range map[string]string{"privacy-v4": w[0], "safety-v2": w[1]} {
			has(now, lang, id, "connexion-externe", false)
			has(now, lang, id, `href="`+current+`"`, true)
			has(now, lang, id, `datetime="2026-11-29"`, true)
		}
		has(now, lang, "privacy", `href="`+w[0]+`/version-4"`, true)
		has(now, lang, "safety", `href="`+w[1]+`/version-2"`, true)
		// Les liens de la page de sécurité archivée mènent à la confidentialité de la même époque.
		has(now, lang, "safety-v2", `href="`+w[0]+`#`, false)
		has(now, lang, "safety-v2", `href="`+w[0]+`/version-4#connexion"`, true)
		for _, id := range []string{"privacy", "safety", "deletion", "contact"} {
			has(now, lang, id, `datetime="2026-12-01">`+w[2], true)
		}
	}
}

// Retours du 03/12 : les règles du serveur sont dites sans réserve de distribution, les nouveautés de l'application
// suivent build5_distribue ; la limite quotidienne de message direct a disparu des pages en vigueur.
func TestBuild5FollowsConfiguration(t *testing.T) {
	old := build(t, load(t, map[string]string{"build4_distribue": "non"}))
	before := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "non"}))
	// Vocabulaire d'avant le build 7 : l'accueil dit ensuite « signal écrit » et « quitter l'astre ».
	after := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build7_distribue": "non"}))
	afterAll := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build6_distribue": "oui", "build7_distribue": "oui", "build8_distribue": "oui"}))
	build7 := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build6_distribue": "oui", "build7_distribue": "oui"}))
	has := func(s *Site, lang, id, needle string, want bool) {
		t.Helper()
		if got := strings.Contains(html.UnescapeString(htmlOf(t, s, lang, id)), needle); got != want {
			t.Errorf("%s/%s : présence de « %s » = %v, attendu %v", lang, id, needle, got, want)
		}
	}
	for lang, needles := range map[string][]string{
		"fr": {"modifier un signal écrit pendant 10 minutes", "quitter l'astre sans rien envoyer"},
		"en": {"edit a written signal for 10 minutes", "leave the star without sending anything"},
	} {
		for _, needle := range needles {
			has(after, lang, "home", needle, false)
			has(build7, lang, "home", needle, true)
		}
	}
	for lang, w := range map[string]struct {
		gone, pending, extinct, quota string
		home                          []string
		current                       [2]string
	}{
		"fr": {"5 nouvelles personnes", "pas encore distribué", "Constellation éteinte", "2 propositions par compte sur 7 jours",
			[]string{"modifier un message écrit pendant 10 minutes", "clore une conversation sans rien envoyer", "La carte d'une personne"},
			[2]string{"/confidentialite", "/securite"}},
		"en": {"5 new people", "not yet distributed", "Extinguished constellation", "2 suggestions per account over 7 days",
			[]string{"edit a written message for 10 minutes", "close a conversation without sending anything", "A person's card"},
			[2]string{"/en/privacy", "/en/safety"}},
	} {
		for _, s := range []*Site{old, before, after} {
			for _, id := range []string{"home", "privacy", "safety", "contact", "deletion", "terms"} {
				has(s, lang, id, w.gone, false)
			}
			has(s, lang, "home", w.quota, true)
			for _, id := range []string{"privacy", "safety"} {
				has(s, lang, id, w.extinct, true)
			}
		}
		for _, needle := range w.home {
			has(old, lang, "home", needle, false)
			has(before, lang, "home", needle, false)
			has(after, lang, "home", needle, true)
		}
		for _, id := range []string{"privacy", "safety"} {
			has(before, lang, id, w.pending, true)
			has(afterAll, lang, id, w.pending, false)
		}
		for id, current := range map[string]string{"privacy-v5": w.current[0], "safety-v3": w.current[1]} {
			has(before, lang, id, w.extinct, false)
			has(before, lang, id, `href="`+current+`"`, true)
			has(before, lang, id, `datetime="2026-12-01"`, true)
		}
		// Notification des réactions : réglage du build 5 ; plus aucune page en vigueur ne dit qu'elles ne notifient jamais.
		for _, s := range []*Site{before, after} {
			has(s, lang, "privacy", `id="notification-reactions"`, true)
			has(s, lang, "privacy", "sees it, with no notification", false)
			has(s, lang, "privacy", "la voit, sans notification", false)
		}
		has(before, lang, "privacy", `href="`+w.current[0]+`/version-5"`, true)
		has(before, lang, "safety", `href="`+w.current[1]+`/version-3"`, true)
		has(before, lang, "safety-v3", `href="`+w.current[0]+`#`, false)
		has(before, lang, "safety-v3", `href="`+w.current[0]+`/version-5#connexion"`, true)
	}
}

// Hors des conditions, « signal » ne s'écrit qu'entre guillemets (ancien nom des astres, ou nom des messages depuis le
// build 7) ou dans le nom d'un réglage ou d'un bouton. L'accueil suit le réglage build4_distribue ; les conditions et les archives restent telles quelles.
func TestSignalIsOnlyTheFormerName(t *testing.T) {
	old := map[string]struct {
		allowed *strings.Replacer
		word    *regexp.Regexp
	}{
		"fr": {strings.NewReplacer("« signal »", "", "« signaux »", "", "« Signaux »", "", "« Visible seulement après mon signal »", "", "« Couper le signal »", "", "« Masquer les profils sans photo »", "",
			"« Seuls les profils vérifiés peuvent m'envoyer un signal »", ""), regexp.MustCompile(`(?i)signa(l|ux)([^\p{L}]|$)`)},
		"en": {strings.NewReplacer("“signal”", "", "“signals”", "", "“Signals”", "", "“Visible only after my signal”", "", "“Mute this signal”", "",
			"“Only verified profiles can send me a signal”", ""), regexp.MustCompile(`(?i)signals?([^\p{L}]|$)`)},
	}
	for _, state := range []string{"non", "oui"} {
		s := build(t, load(t, map[string]string{"build4_distribue": state, "build7_distribue": "non"}))
		ids := []string{"privacy", "safety", "contact", "deletion"}
		if state == "oui" {
			ids = append(ids, "home")
		}
		for lang, o := range old {
			for _, id := range ids {
				text := o.allowed.Replace(html.UnescapeString(stripRe.ReplaceAllString(mainOf(t, htmlOf(t, s, lang, id)), " ")))
				if at := o.word.FindStringIndex(text); at != nil {
					t.Errorf("[build 4 %s] %s/%s : ancien nom « signal » : …%s…", state, lang, id,
						strings.ToValidUTF8(text[max(0, at[0]-60):min(len(text), at[1]+40)], ""))
				}
			}
		}
	}
}

func TestNoEmptyPromises(t *testing.T) {
	s := build(t, variants(t)["actuel"])
	forbidden := []string{"jamais de publicité", "aucune publicité, jamais", "never show ads", "ad-free forever",
		"100 % sûr", "100% safe", "sans faux profils", "no fake profiles", "play.google.com/store", "apps.apple.com", "ec.europa.eu/consumers/odr"}
	for _, lang := range languages {
		for _, id := range allIDs() {
			page := strings.ToLower(htmlOf(t, s, lang, id))
			for _, f := range forbidden {
				if strings.Contains(page, strings.ToLower(f)) {
					t.Errorf("%s/%s : formulation à éviter : %s", lang, id, f)
				}
			}
			// L'application n'est pas publiée : Google Play n'est lié que pour le test, depuis la page dédiée.
			if id != "tester" && strings.Contains(page, "play.google.com") {
				t.Errorf("%s/%s : lien Google Play hors de la page des testeurs", lang, id)
			}
		}
	}
}

// Badge « Première étoile » : présenté sur l'accueil et la page des testeurs seulement tant que la période de test est
// ouverte ET que le build 5 est distribué. Les likes et les invitations suivent build5_distribue. Les conditions n'en disent rien.
func TestFirstStarFollowsTestPeriod(t *testing.T) {
	for _, c := range []struct{ build5, period string }{{"non", "oui"}, {"non", "non"}, {"oui", "oui"}, {"oui", "non"}} {
		s := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": c.build5, "periode_de_test": c.period}))
		has := func(lang, id, needle string, want bool) {
			t.Helper()
			if got := strings.Contains(html.UnescapeString(htmlOf(t, s, lang, id)), needle); got != want {
				t.Errorf("[build 5 %s, période %s] %s/%s : présence de « %s » = %v, attendu %v", c.build5, c.period, lang, id, needle, got, want)
			}
		}
		for lang, w := range map[string]struct{ badge, like, invite, terms string }{
			"fr": {"A rejoint ProximaS dans ses débuts", "Like une photo.", "inviter des proches", "Première étoile"},
			"en": {"Joined ProximaS in its early days", "Like a photo.", "You can invite people", "First Star"},
		} {
			for _, id := range []string{"home", "tester"} {
				has(lang, id, w.badge, c.build5 == "oui" && c.period == "oui")
				has(lang, id, w.like, c.build5 == "oui")
			}
			has(lang, "home", w.invite, c.build5 == "oui")
			// L'application partage l'adresse de l'accueil : elle doit mener à la page des testeurs.
			p, _ := pageByID("tester")
			has(lang, "home", `href="`+p.paths[lang]+`"`, true)
			has(lang, "terms", w.terms, false)
			has(lang, "terms", "premiere-etoile", false)
		}
	}
}

// La confidentialité décrit les retours, les likes et le badge dans tous les états : le serveur les traite dès sa mise
// à jour, avant la distribution du build 5 et après la fermeture de la période de test.
func TestPrivacyAlwaysCoversBuild5Data(t *testing.T) {
	for _, c := range []struct{ build5, period string }{{"non", "oui"}, {"non", "non"}, {"oui", "oui"}, {"oui", "non"}} {
		s := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": c.build5, "periode_de_test": c.period}))
		for lang, needles := range map[string][]string{
			"fr": {"1000 caractères au plus", "au plus tard 180 jours après l'envoi", "les 3 dernières personnes", "toutes les personnes qui ont liké ses photos", "sans le nom des personnes", "Tes contacts ne sont pas lus"},
			"en": {"1000 characters at most", "at the latest 180 days after you send it", "the last 3 people", "everyone who liked their photos", "without people's names", "Your contacts are not read"},
		} {
			page := html.UnescapeString(htmlOf(t, s, lang, "privacy"))
			for _, n := range append(needles, `id="retours"`, `id="likes"`, `id="premiere-etoile"`) {
				if !strings.Contains(page, n) {
					t.Errorf("[build 5 %s, période %s] %s/privacy : « %s » absent", c.build5, c.period, lang, n)
				}
			}
		}
	}
}

// Photo principale (04/12) : la règle du serveur est dite sans réserve, la demande de vérification suit
// build6_distribue ; moments entre amis admis en secondaire, mineurs et tiers sans accord toujours interdits.
func TestMainPhotoRules(t *testing.T) {
	before := build(t, load(t, map[string]string{"build6_distribue": "non"}))
	after := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build6_distribue": "oui"}))
	has := func(s *Site, lang, id, needle string, want bool) {
		t.Helper()
		if got := strings.Contains(html.UnescapeString(htmlOf(t, s, lang, id)), needle); got != want {
			t.Errorf("%s/%s : présence de « %s » = %v, attendu %v", lang, id, needle, got, want)
		}
	}
	for lang, w := range map[string]struct {
		pending, onlyYou, minor, template, privacy, terms string
	}{
		"fr": {"pas encore distribué", "Tes photos ne doivent montrer que toi", "toute photo montrant un mineur", "aucun gabarit biométrique", "/confidentialite", "/conditions"},
		"en": {"not yet distributed", "Your photos must only show you", "any photo showing a minor", "no biometric template", "/en/privacy", "/en/terms"},
	} {
		for _, id := range []string{"privacy", "terms"} {
			has(before, lang, id, w.pending, true)
			has(after, lang, id, w.pending, false)
			has(before, lang, id, w.onlyYou, false)
			has(before, lang, id, `datetime="`+legalDates[id]+`"`, true)
		}
		has(before, lang, "terms", w.minor, true)
		has(before, lang, "terms", `id="photos"`, true)
		has(before, lang, "privacy", w.template, true)
		has(before, lang, "privacy", `id="photo-principale"`, true)
		has(before, lang, "privacy", `href="`+w.privacy+`/version-6"`, true)
		has(before, lang, "terms", `href="`+w.terms+`/version-2"`, true)
		has(before, lang, "privacy-v6", `id="photo-principale"`, false)
		has(before, lang, "privacy-v6", `datetime="2026-12-03"`, true)
		has(before, lang, "terms-v2", `id="photos"`, false)
		has(before, lang, "terms-v2", w.onlyYou, true)
		has(before, lang, "terms-v2", `href="`+w.privacy+`#`, false)
		has(before, lang, "privacy-v6", `href="`+w.terms+`#`, false)
	}
}

// Notifications (04/12) : plus aucune page en vigueur ne dit qu'elles disent seulement « Tu as du nouveau » ou
// qu'un like n'en envoie aucune ; le réglage dans l'application suit build6_distribue.
func TestDetailedNotifications(t *testing.T) {
	before := build(t, load(t, map[string]string{"build6_distribue": "non"}))
	after := build(t, load(t, map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build6_distribue": "oui"}))
	has := func(s *Site, lang, id, needle string, want bool) {
		t.Helper()
		if got := strings.Contains(html.UnescapeString(htmlOf(t, s, lang, id)), needle); got != want {
			t.Errorf("%s/%s : présence de « %s » = %v, attendu %v", lang, id, needle, got, want)
		}
	}
	for lang, w := range map[string]struct {
		pending, setting, safety string
		gone                     []string
	}{
		"fr": {"pas encore distribué", "couper certains types", "/securite",
			[]string{"disent seulement « Tu as du nouveau »", "dit seulement « Tu as du nouveau », sans nom", "La notification reste neutre", "un message générique"}},
		"en": {"not yet distributed", "turn off certain types", "/en/safety",
			[]string{"only say “You have something new”.", "only says “You have something new”, with no name", "The notification stays neutral", "a generic message"}},
	} {
		for _, s := range []*Site{before, after} {
			for _, g := range w.gone[1:] {
				has(s, lang, "privacy", g, false)
			}
			has(s, lang, "home", w.gone[0], false)
			has(s, lang, "privacy", `id="notifications"`, true)
		}
		has(before, lang, "home", w.setting, false)
		has(after, lang, "home", w.setting, true)
		for _, id := range []string{"privacy", "safety"} {
			has(before, lang, id, w.pending, true)
			has(after, lang, id, w.pending, false)
		}
		has(before, lang, "safety", `href="`+w.safety+`/version-4"`, true)
		has(before, lang, "safety-v4", "#notifications", false)
		has(before, lang, "safety-v4", `datetime="2026-12-03"`, true)
	}
}

// legalDates : date en bas des pages en vigueur (confidentialité : date_textes ; conditions : date figée).
var legalDates = map[string]string{"privacy": "2026-12-24", "terms": "2026-12-24"}

// Build 7 (04/12) : participation volontaire aux tests et retrait des comptes de test fictifs. Seul le message de
// l'application suit build7_distribue ; les versions remplacées le même jour restent consultables.
func TestTestParticipation(t *testing.T) {
	values := map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build6_distribue": "oui", "build7_distribue": "non"}
	before := build(t, load(t, values))
	values["build7_distribue"] = "oui"
	after := build(t, load(t, values))
	has := func(s *Site, lang, id, needle string, want bool) {
		t.Helper()
		if got := strings.Contains(html.UnescapeString(htmlOf(t, s, lang, id)), needle); got != want {
			t.Errorf("%s/%s : présence de « %s » = %v, attendu %v", lang, id, needle, got, want)
		}
	}
	for lang, w := range map[string]struct {
		pending, join, never, fictitious, former, privacy, terms string
	}{
		"fr": {"pas encore distribué", "J'accepte de participer aux tests", "n'est jamais montrée hors compatibilité", "sont retirés depuis le 4 décembre 2026", "leur réserver des profils de test", "/confidentialite", "/conditions"},
		"en": {"not yet distributed", "I agree to take part in the tests", "is never shown beyond compatibility", "have been withdrawn since 4 December 2026", "reserve test profiles", "/en/privacy", "/en/terms"},
	} {
		for _, id := range []string{"privacy", "terms"} {
			has(before, lang, id, w.pending, true)
			has(after, lang, id, w.pending, false)
			has(before, lang, id, w.never, true)
			has(before, lang, id, `datetime="`+legalDates[id]+`"`, true)
		}
		has(before, lang, "privacy", w.join, true)
		has(before, lang, "privacy", w.fictitious, true)
		has(before, lang, "privacy", w.former, false)
		has(before, lang, "privacy", `href="`+w.privacy+`/version-7"`, true)
		has(before, lang, "terms", `href="`+w.terms+`/version-3"`, true)
		has(before, lang, "privacy-v7", w.former, true)
		has(before, lang, "privacy-v7", w.join, false)
		has(before, lang, "privacy-v7", `datetime="2026-12-04"`, true)
		has(before, lang, "privacy-v7", `href="`+w.terms+`#`, false)
		has(before, lang, "terms-v3", w.never, false)
		has(before, lang, "terms-v3", `href="`+w.privacy+`#`, false)
	}
}

// Retours du build 7 (04/12) : photos facultatives et cadrage, badge lié à la photo principale, « Couper le signal ».
// La page sécurité remplacée reste consultable.
func TestBuild7Returns(t *testing.T) {
	values := map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build6_distribue": "oui", "build7_distribue": "non"}
	before := build(t, load(t, values))
	values["build7_distribue"] = "oui"
	after := build(t, load(t, values))
	has := func(s *Site, lang, id, needle string, want bool) {
		t.Helper()
		if got := strings.Contains(html.UnescapeString(htmlOf(t, s, lang, id)), needle); got != want {
			t.Errorf("%s/%s : présence de « %s » = %v, attendu %v", lang, id, needle, got, want)
		}
	}
	for lang, w := range map[string]struct {
		pending, mute, badge, oldBadge, newStar, safety string
	}{
		"fr": {"pas encore distribué", "Couper le signal", "seule photo principale", "Jusqu'à cette mise à jour du serveur", "Une étoile bleue signale un nouveau profil", "/securite"},
		"en": {"not yet distributed", "Mute this signal", "main photo only", "Until that server update", "A blue star marks a new profile", "/en/safety"},
	} {
		for _, id := range []string{"privacy", "terms", "safety", "deletion"} {
			has(before, lang, id, w.pending, true)
			has(after, lang, id, w.pending, false)
		}
		for _, id := range []string{"privacy", "terms", "safety"} {
			has(before, lang, id, w.badge, true)
		}
		for id, archive := range map[string]string{"privacy": "privacy-v7", "safety": "safety-v5"} {
			has(before, lang, id, w.mute, true)
			has(before, lang, archive, w.mute, false)
		}
		has(before, lang, "privacy", w.oldBadge, true)
		has(after, lang, "privacy", w.oldBadge, false)
		has(before, lang, "privacy", `id="cadrage"`, true)
		has(before, lang, "privacy", `id="sourdine"`, true)
		has(before, lang, "home", w.mute, false)
		has(before, lang, "home", w.newStar, false)
		has(after, lang, "home", w.mute, true)
		has(after, lang, "home", w.newStar, true)
		has(before, lang, "safety", `href="`+w.safety+`/version-5"`, true)
		has(before, lang, "safety-v5", `datetime="2026-12-04"`, true)
	}
}

// Publicités (07/12) : codées dans l'application mais ouvertes plus tard au back-office. Les textes doivent rester
// vrais avant comme après, sans interrupteur : « peut afficher », « quand les publicités sont ouvertes ». Aucune page
// en vigueur n'affirme l'absence de publicité ni ne la promet comme argument.
func TestAdvertisingTexts(t *testing.T) {
	for name, c := range variants(t) {
		s := build(t, c)
		for lang, w := range map[string]struct {
			never         []string
			home, may     string
			open, choices string
		}{
			"fr": {[]string{"sans publicité", "n'affiche pas de publicité", "aucun outil publicitaire"}, "jusqu'à 100 pour la journée", "L'application peut afficher des publicités", "publicités à récompense sont ouvertes", "Choix publicitaires"},
			"en": {[]string{"ad-free", "without ads", "shows no advertising", "no advertising tool"}, "up to 100 for the day", "The app may show", "rewarded ads are open", "Ad choices"},
		} {
			for _, p := range pageDefs {
				if strings.Contains(p.id, "-v") {
					continue // archives : textes figés
				}
				page := strings.ToLower(html.UnescapeString(htmlOf(t, s, lang, p.id)))
				for _, f := range w.never {
					if strings.Contains(page, f) {
						t.Errorf("[%s] %s/%s : formulation à éviter : %s", name, lang, p.id, f)
					}
				}
			}
			has := func(id, needle string) {
				t.Helper()
				page := htmlOf(t, s, lang, id)
				// Le texte sans les balises : un lien peut couper une phrase.
				if !strings.Contains(html.UnescapeString(page), needle) && !strings.Contains(html.UnescapeString(strings.ReplaceAll(strings.ReplaceAll(page, `<a href="#publicites">`, ""), "</a>", "")), needle) {
					t.Errorf("[%s] %s/%s : « %s » absent", name, lang, id, needle)
				}
			}
			has("home", w.home)
			has("home", w.may)
			for _, id := range []string{"home", "terms", "privacy", "safety"} {
				has(id, w.open)
			}
			has("privacy", `id="publicites"`)
			has("privacy", "Google AdMob")
			has("privacy", "UMP")
			has("privacy", w.choices)
			has("terms", `id="publicites"`)
			has("safety", `id="publicites"`)
			for _, id := range []string{"privacy", "safety", "terms", "child-safety"} {
				has(id, `class="langnote"`)
			}
			for id, old := range map[string]string{"privacy": "privacy-v9", "safety": "safety-v7", "terms": "terms-v4"} {
				p, _ := pageByID(old)
				has(id, `href="`+p.paths[lang]+`"`)
				if strings.Contains(htmlOf(t, s, lang, old), `id="publicites"`) {
					t.Errorf("%s/%s : archive modifiée", lang, old)
				}
			}
		}
	}
}

// Retours du 05/12 (build 8) : personnes trans, plusieurs photos, « Mon profil » en tuiles. La confidentialité les
// décrit toujours ; la réserve et l'accueil suivent build8_distribue. Les pages remplacées restent consultables.
func TestBuild8Returns(t *testing.T) {
	values := map[string]string{"build3_distribue": "oui", "build4_distribue": "oui", "build5_distribue": "oui", "build6_distribue": "oui", "build7_distribue": "oui", "build8_distribue": "non"}
	before := build(t, load(t, values))
	values["build8_distribue"] = "oui"
	after := build(t, load(t, values))
	has := func(s *Site, lang, id, needle string, want bool) {
		t.Helper()
		if got := strings.Contains(html.UnescapeString(htmlOf(t, s, lang, id)), needle); got != want {
			t.Errorf("%s/%s : présence de « %s » = %v, attendu %v", lang, id, needle, got, want)
		}
	}
	for lang, w := range map[string]struct {
		pending, show, tile, home, privacy, safety string
	}{
		"fr": {"pas encore distribué", "Afficher sur ma fiche", "tuile « Paramètres »", "Des personnes trans", "/confidentialite", "/securite"},
		"en": {"not yet distributed", "Show on my profile", "“Settings” tile", "Trans people", "/en/privacy", "/en/safety"},
	} {
		for _, id := range []string{"privacy", "safety", "contact", "deletion"} {
			has(before, lang, id, w.pending, true)
			has(after, lang, id, w.pending, false)
		}
		for _, s := range []*Site{before, after} {
			has(s, lang, "privacy", `id="personnes-trans"`, true)
			has(s, lang, "privacy", w.show, true)
			has(s, lang, "privacy", `datetime="2026-12-24"`, true)
			has(s, lang, "safety", w.tile, true)
		}
		has(before, lang, "home", w.home, false)
		has(after, lang, "home", w.home, true)
		has(before, lang, "privacy", `href="`+w.privacy+`/version-8"`, true)
		has(before, lang, "safety", `href="`+w.safety+`/version-6"`, true)
		for _, id := range []string{"privacy-v8", "safety-v6"} {
			has(before, lang, id, `datetime="2026-12-04"`, true)
			has(before, lang, id, `id="personnes-trans"`, false)
			has(before, lang, id, w.pending, false)
		}
		has(before, lang, "safety-v6", `href="`+w.privacy+`#`, false)
	}
}

// Ordre de Mon ciel (08/12) : aucune page en vigueur ne dit que le rang d'un profil à distance masquée est tiré au
// hasard, ni que le voir n'apprend rien sur sa distance. Les pages remplacées restent consultables.
func TestSkyOrderTexts(t *testing.T) {
	for name, c := range variants(t) {
		s := build(t, c)
		for lang, w := range map[string]struct {
			never                []string
			home, privacy, terms string
		}{
			"fr": {[]string{"place tirée au hasard", "rang des personnes qui masquent leur distance", "rang d'une personne qui masque sa distance", "sont placés au hasard", "l'ordre est mélangé chaque jour", "lui apprend alors rien sur ta distance. toi"}, "refléter ta proximité", "y compris celles qui masquent leur distance", "leur rang peut la refléter"},
			"en": {[]string{"randomly chosen spot", "rank of people who hide their distance", "are placed at random", "the order is shuffled every day", "tells them nothing about your distance. you"}, "reflect how close you are", "including people who hide their distance", "their rank may reflect it"},
		} {
			for _, p := range pageDefs {
				if strings.Contains(p.id, "-v") {
					continue // archives : textes figés
				}
				page := strings.ToLower(html.UnescapeString(htmlOf(t, s, lang, p.id)))
				for _, f := range w.never {
					if strings.Contains(page, f) {
						t.Errorf("[%s] %s/%s : ancienne formulation : %s", name, lang, p.id, f)
					}
				}
			}
			for id, needle := range map[string]string{"home": w.home, "privacy": w.privacy, "terms": w.terms} {
				if !strings.Contains(html.UnescapeString(htmlOf(t, s, lang, id)), needle) {
					t.Errorf("[%s] %s/%s : « %s » absent", name, lang, id, needle)
				}
			}
			for id, old := range map[string]string{"privacy": "privacy-v10", "terms": "terms-v5"} {
				p, _ := pageByID(old)
				if !strings.Contains(htmlOf(t, s, lang, id), `href="`+p.paths[lang]+`"`) {
					t.Errorf("[%s] %s/%s : lien vers l'archive %s absent", name, lang, id, old)
				}
				if !strings.Contains(htmlOf(t, s, lang, old), `datetime="2026-12-07"`) {
					t.Errorf("%s/%s : date de l'archive", lang, old)
				}
			}
		}
	}
}

// Astres sans quota, 24 h par personne (08/12) : aucune page en vigueur n'annonce encore un quota quotidien ni la
// carence de 30 jours (les paragraphes « Changements » racontent l'histoire) ; les 3 messages avant réponse restent.
// Les pages remplacées restent consultables. Les captures d'écran suivent build14_distribue.
func TestStarRulesAndScreenshotTexts(t *testing.T) {
	history := regexp.MustCompile(`(?s)<section id="changements">.*?</section>`)
	current := func(s *Site, lang, id string) string {
		return strings.ToLower(history.ReplaceAllString(html.UnescapeString(htmlOf(t, s, lang, id)), ""))
	}
	words := map[string]struct {
		never               []string
		kept, before, after string
	}{
		"fr": {[]string{"5 astres par jour", "5 signaux par jour", "30 jours après son envoi", "attendre 30 jours", "moins de 30 jours", "limite quotidienne", "ton quota"},
			"3 messages au", "android seulement", "n'est pas garantie"},
		"en": {[]string{"5 stars a day", "5 signals a day", "30 days after sending", "wait 30 days", "less than 30 days old", "daily limit may", "your quota"},
			"3 messages at most", "android only", "is not guaranteed"},
	}
	for name, c := range variants(t) {
		s := build(t, c)
		for lang, w := range words {
			for _, p := range pageDefs {
				if strings.Contains(p.id, "-v") {
					continue // archives : textes figés
				}
				for _, f := range w.never {
					if strings.Contains(current(s, lang, p.id), f) {
						t.Errorf("[%s] %s/%s : ancienne limite : %s", name, lang, p.id, f)
					}
				}
			}
			for _, id := range []string{"terms", "safety", "privacy"} {
				if !strings.Contains(current(s, lang, id), w.kept) {
					t.Errorf("[%s] %s/%s : la limite avant réponse manque", name, lang, id)
				}
			}
			for id, old := range map[string]string{"terms": "terms-v7", "privacy": "privacy-v12", "safety": "safety-v8"} {
				p, _ := pageByID(old)
				if !strings.Contains(htmlOf(t, s, lang, id), `href="`+p.paths[lang]+`"`) {
					t.Errorf("[%s] %s/%s : lien vers l'archive %s absent", name, lang, id, old)
				}
			}
		}
	}
	for _, on := range []string{"non", "oui"} {
		s := build(t, load(t, map[string]string{"build14_distribue": on, "photos_privees": "oui", "lot7_serveur_deploye": "oui"}))
		for lang, w := range words {
			for _, id := range []string{"home", "terms", "safety", "privacy"} {
				page := current(s, lang, id)
				if strings.Contains(page, w.before) != (on == "non") {
					t.Errorf("%s/%s, build14_distribue = %s : « %s »", lang, id, on, w.before)
				}
				if id != "home" && strings.Contains(page, w.after) != (on == "oui") {
					t.Errorf("%s/%s, build14_distribue = %s : « %s »", lang, id, on, w.after)
				}
			}
		}
	}
}

// Vérification de l'âge à la main (09/12) : sous verif_age_manuelle_deployee, les pages la décrivent (et lient les archives
// privacy-v13, terms-v8, safety-v9) ; à « non », elles gardent les textes d'avant et ne la mentionnent pas. La correction
// sur l'âge accepté du test vaut dans les deux états.
func TestManualAgeCheckFollowsSwitch(t *testing.T) {
	type words struct {
		manual                        []string
		before, accepted, oldAccepted string
	}
	w := map[string]words{
		"fr": {[]string{"le vérifier à la main", "vérifier ton âge à la main", "vérifier l'âge d'un compte à la main"}, "vérification externe", "un âge accepté", "un âge vérifié"},
		"en": {[]string{"check it by hand", "check your age by hand", "check an account's age by hand"}, "external check", "an accepted age", "a verified age"},
	}
	pages := []string{"home", "privacy", "terms", "safety", "child-safety"}
	archives := map[string]string{"privacy": "privacy-v13", "terms": "terms-v8", "safety": "safety-v9"}
	for _, on := range []string{"non", "oui"} {
		s := build(t, load(t, map[string]string{"verif_age_manuelle_deployee": on}))
		for lang, x := range w {
			for _, id := range pages {
				page := htmlOf(t, s, lang, id)
				plain := html.UnescapeString(page)
				// Les paragraphes « Changements » et l'éligibilité (correction de fait) ne comptent pas ici.
				body := regexp.MustCompile(`(?s)<section id="changements">.*?</section>`).ReplaceAllString(plain, "")
				hasManual := false
				for _, m := range x.manual {
					hasManual = hasManual || strings.Contains(body, m)
				}
				if hasManual != (on == "oui") {
					t.Errorf("%s/%s, switch %s : mention de la vérification à la main : %v", lang, id, on, hasManual)
				}
				if id != "home" && strings.Contains(plain, "#verification-age") != (on == "oui") {
					t.Errorf("%s/%s, switch %s : lien vers #verification-age", lang, id, on)
				}
				if id != "terms" && id != "privacy" && strings.Contains(body, x.before) != (on == "non") {
					t.Errorf("%s/%s, switch %s : « %s »", lang, id, on, x.before)
				}
			}
			priv := htmlOf(t, s, lang, "privacy")
			if strings.Contains(priv, `id="verification-age"`) != (on == "oui") {
				t.Errorf("%s/privacy, switch %s : section verification-age", lang, on)
			}
			if !strings.Contains(priv, x.accepted) || strings.Contains(priv, x.oldAccepted) {
				t.Errorf("%s/privacy, switch %s : éligibilité au test (âge accepté)", lang, on)
			}
			for id, old := range archives {
				p, _ := pageByID(old)
				has := strings.Contains(htmlOf(t, s, lang, id), `href="`+p.paths[lang]+`"`)
				// La confidentialité cite toujours privacy-v13 (correction de fait) ; les autres seulement à « oui ».
				if has != (on == "oui" || id == "privacy") {
					t.Errorf("%s/%s, switch %s : lien vers %s : %v", lang, id, on, old, has)
				}
				if !strings.Contains(htmlOf(t, s, lang, old), `datetime="2026-12-09"`) {
					t.Errorf("%s/%s : date de l'archive", lang, old)
				}
			}
		}
	}
}

// Accueil « page d'app » (lot 1, 19/12) : chaque bouton de téléchargement n'existe que si son lien est rempli, sans badge de
// magasin, sans date, sans compteur ; l'aperçu n'utilise que des fichiers présents ; le parcours TestFlight a quatre étapes.
func TestHomeDownloadBlockFollowsLinks(t *testing.T) {
	const tf = "https://testflight.apple.com/join/essai"
	cases := map[string]map[string]string{
		"les deux":     {"lien_testflight": tf},
		"sans iPhone":  {"lien_testflight": ""},
		"sans Android": {"lien_testflight": tf, "lien_groupe_google": ""},
		"sans test":    {"lien_testflight": tf, "lien_test_play": ""},
		"rien":         {"lien_testflight": "", "lien_groupe_google": "", "lien_test_play": ""},
	}
	btn := map[string][2]string{
		"fr": {"Tester sur iPhone", "Tester sur Android"},
		"en": {"Test on iPhone", "Test on Android"},
	}
	for name, change := range cases {
		s := build(t, load(t, change))
		wantIOS := change["lien_testflight"] != ""
		wantAndroid := name == "les deux" || name == "sans iPhone"
		for _, lang := range languages {
			page := htmlOf(t, s, lang, "home")
			if got := strings.Contains(page, `href="`+tf+`"`); got != wantIOS {
				t.Errorf("[%s] %s : bouton iPhone = %v, attendu %v", name, lang, got, wantIOS)
			}
			if got := strings.Contains(page, btn[lang][0]); got != wantIOS {
				t.Errorf("[%s] %s : libellé iPhone = %v, attendu %v", name, lang, got, wantIOS)
			}
			if got := strings.Contains(page, btn[lang][1]); got != wantAndroid {
				t.Errorf("[%s] %s : libellé Android = %v, attendu %v", name, lang, got, wantAndroid)
			}
			if strings.Contains(page, "play.google.com") || strings.Contains(page, "apps.apple.com") || strings.Contains(page, "groups.google.com") {
				t.Errorf("[%s] %s : lien de magasin ou de groupe sur l'accueil", name, lang)
			}
			if got := strings.Contains(page, `id="telecharger"`); !got {
				t.Errorf("[%s] %s : bloc de téléchargement absent", name, lang)
			}
			if wantIOS || wantAndroid {
				if !strings.Contains(page, `class="dl-aide"`) {
					t.Errorf("[%s] %s : lien « comment ça marche » absent", name, lang)
				}
			} else if strings.Contains(page, `class="dl-liste"`) || strings.Contains(page, `class="dl-aide"`) {
				t.Errorf("[%s] %s : liste de boutons sans aucun lien", name, lang)
			}
			if wantAndroid && !strings.Contains(page, `#android"`) {
				t.Errorf("[%s] %s : le bouton Android doit mener aux deux étapes de la page des testeurs", name, lang)
			}
			low := strings.ToLower(page)
			for _, bad := range []string{"app store badge", "google play badge", "disponible sur l'app store", "available on the app store", "bientôt", "coming soon", "téléchargements", "downloads"} {
				if strings.Contains(low, bad) {
					t.Errorf("[%s] %s : formulation à éviter : %s", name, lang, bad)
				}
			}
			for _, m := range regexp.MustCompile(`/static/img/app-[a-z]+-(fr|en)-\d+\.jpg`).FindAllString(page, -1) {
				if s.pages[m] == nil {
					t.Errorf("[%s] %s : image d'aperçu absente : %s", name, lang, m)
				}
				if !strings.Contains(m, "-"+lang+"-") {
					t.Errorf("[%s] %s : image d'une autre langue : %s", name, lang, m)
				}
			}
		}
	}
	// Parcours TestFlight : quatre étapes et un lien d'invitation, seulement avec le lien.
	on := build(t, load(t, map[string]string{"lien_testflight": tf}))
	for _, lang := range languages {
		page := htmlOf(t, on, lang, "tester")
		sec := page[strings.Index(page, `<section id="iphone">`):strings.Index(page, `<section id="donnees">`)]
		if n := strings.Count(sec, `<li class="carte">`); n != 4 {
			t.Errorf("%s : %d étapes TestFlight, attendu 4", lang, n)
		}
		if n := strings.Count(sec, `href="`+tf+`"`); n != 1 {
			t.Errorf("%s : %d liens TestFlight, attendu 1", lang, n)
		}
	}
}

// La version web n'apparaît (bouton, texte propre au navigateur, textes légaux) que si lien_version_web est rempli.
func TestWebVersionFollowsLink(t *testing.T) {
	const web = "https://app.proximas.be"
	off := build(t, load(t, map[string]string{"lien_version_web": ""}))
	on := build(t, load(t, map[string]string{"lien_version_web": web}))
	buttons := map[string]string{"fr": "Ouvrir la version web", "en": "Open the web version"}
	for _, lang := range languages {
		for _, id := range []string{"home", "tester", "privacy", "terms"} {
			po, pn := htmlOf(t, off, lang, id), htmlOf(t, on, lang, id)
			where := lang + "/" + id
			if strings.Contains(po, "app.proximas.be") || strings.Contains(po, `id="version-web"`) || strings.Contains(po, `id="web"`) ||
				strings.Contains(po, "px_at") || strings.Contains(po, "sessionStorage") {
				t.Errorf("%s : texte de la version web visible sans lien", where)
			}
			if id == "home" || id == "tester" {
				if strings.Contains(po, buttons[lang]) {
					t.Errorf("%s : bouton visible sans lien", where)
				}
				if !strings.Contains(pn, `href="`+web+`"`) || !strings.Contains(pn, buttons[lang]) {
					t.Errorf("%s : bouton absent avec le lien", where)
				}
			}
			if id == "privacy" || id == "terms" {
				if !strings.Contains(pn, `id="version-web"`) {
					t.Errorf("%s : passage sur la version web absent avec le lien", where)
				}
			}
			if id == "privacy" {
				for _, want := range []string{"HttpOnly", "SameSite=Strict", "sessionStorage", "px_at", "px_rt"} {
					if !strings.Contains(pn, want) {
						t.Errorf("%s : « %s » absent du passage sur la version web", where, want)
					}
				}
			}
			if id == "home" || id == "tester" {
				sec := pn
				if i := strings.Index(pn, `id="version-web"`); i >= 0 && id == "home" {
					sec = pn[i : i+900]
				} else if i := strings.Index(pn, `<section id="web">`); i >= 0 {
					sec = pn[i:strings.Index(pn, `<section id="donnees">`)]
				}
				for _, bad := range []string{"apple", "app store", "badge", "rejet", "rejected"} {
					if strings.Contains(strings.ToLower(sec), bad) {
						t.Errorf("%s : mention à éviter près du bouton web : %s", where, bad)
					}
				}
			}
		}
	}
}
