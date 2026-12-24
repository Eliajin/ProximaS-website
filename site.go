package main

import (
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"encoding/xml"
	"fmt"
	"html"
	"html/template"
	"io/fs"
	"path"
	"regexp"
	"strings"
	"time"
)

// pageDef : une page du site, avec son adresse dans chaque langue.
type pageDef struct {
	id    string
	paths map[string]string
	legal bool   // note sur les langues et date des textes
	date  string // date figée : version archivée, ou page qui ne change pas avec les autres (vide : date_textes)
	text  bool   // page de texte (colonne étroite) qui n'est pas un texte légal
}

// pageDefs : les adresses françaises sont utilisées par l'application et les magasins : ne pas les changer.
var pageDefs = []pageDef{
	{id: "home", paths: map[string]string{"fr": "/", "en": "/en/"}},
	{id: "how", text: true, paths: map[string]string{"fr": "/comment-ca-marche", "en": "/en/how-it-works"}},
	{id: "faq", text: true, paths: map[string]string{"fr": "/faq", "en": "/en/faq"}},
	{id: "tester", text: true, paths: map[string]string{"fr": "/devenir-testeur", "en": "/en/become-a-tester"}},
	{id: "safety", legal: true, paths: map[string]string{"fr": "/securite", "en": "/en/safety"}},
	{id: "privacy", legal: true, paths: map[string]string{"fr": "/confidentialite", "en": "/en/privacy"}},
	// Normes de sécurité des enfants (exigence de Google Play) : adresse stable, donnée à la Play Console. Date propre à la page.
	{id: "child-safety", legal: true, date: "2026-12-09", paths: map[string]string{"fr": "/securite-enfants", "en": "/en/child-safety"}},
	// Conditions : date de leur dernier changement, à mettre à jour ici avec le texte (date_textes ne les concerne pas).
	{id: "terms", legal: true, date: "2026-12-24", paths: map[string]string{"fr": "/conditions", "en": "/en/terms"}},
	// Archives : texte figé (content/<langue>/<id>.html), jamais modifié après publication.
	{id: "terms-v1", legal: true, date: "2026-11-26", paths: map[string]string{"fr": "/conditions/version-1", "en": "/en/terms/version-1"}},
	{id: "terms-v2", legal: true, date: "2026-11-27", paths: map[string]string{"fr": "/conditions/version-2", "en": "/en/terms/version-2"}},
	{id: "terms-v3", legal: true, date: "2026-12-04", paths: map[string]string{"fr": "/conditions/version-3", "en": "/en/terms/version-3"}},
	{id: "terms-v4", legal: true, date: "2026-12-04", paths: map[string]string{"fr": "/conditions/version-4", "en": "/en/terms/version-4"}},
	{id: "terms-v5", legal: true, date: "2026-12-07", paths: map[string]string{"fr": "/conditions/version-5", "en": "/en/terms/version-5"}},
	{id: "terms-v6", legal: true, date: "2026-12-08", paths: map[string]string{"fr": "/conditions/version-6", "en": "/en/terms/version-6"}},
	{id: "terms-v7", legal: true, date: "2026-12-08", paths: map[string]string{"fr": "/conditions/version-7", "en": "/en/terms/version-7"}},
	{id: "terms-v8", legal: true, date: "2026-12-09", paths: map[string]string{"fr": "/conditions/version-8", "en": "/en/terms/version-8"}},
	{id: "privacy-v1", legal: true, date: "2026-11-26", paths: map[string]string{"fr": "/confidentialite/version-1", "en": "/en/privacy/version-1"}},
	{id: "privacy-v2", legal: true, date: "2026-11-27", paths: map[string]string{"fr": "/confidentialite/version-2", "en": "/en/privacy/version-2"}},
	{id: "privacy-v3", legal: true, date: "2026-11-27", paths: map[string]string{"fr": "/confidentialite/version-3", "en": "/en/privacy/version-3"}},
	{id: "privacy-v4", legal: true, date: "2026-11-29", paths: map[string]string{"fr": "/confidentialite/version-4", "en": "/en/privacy/version-4"}},
	{id: "privacy-v5", legal: true, date: "2026-12-01", paths: map[string]string{"fr": "/confidentialite/version-5", "en": "/en/privacy/version-5"}},
	{id: "privacy-v6", legal: true, date: "2026-12-03", paths: map[string]string{"fr": "/confidentialite/version-6", "en": "/en/privacy/version-6"}},
	{id: "privacy-v7", legal: true, date: "2026-12-04", paths: map[string]string{"fr": "/confidentialite/version-7", "en": "/en/privacy/version-7"}},
	{id: "privacy-v8", legal: true, date: "2026-12-04", paths: map[string]string{"fr": "/confidentialite/version-8", "en": "/en/privacy/version-8"}},
	{id: "privacy-v9", legal: true, date: "2026-12-05", paths: map[string]string{"fr": "/confidentialite/version-9", "en": "/en/privacy/version-9"}},
	{id: "privacy-v10", legal: true, date: "2026-12-07", paths: map[string]string{"fr": "/confidentialite/version-10", "en": "/en/privacy/version-10"}},
	{id: "privacy-v11", legal: true, date: "2026-12-08", paths: map[string]string{"fr": "/confidentialite/version-11", "en": "/en/privacy/version-11"}},
	{id: "privacy-v12", legal: true, date: "2026-12-08", paths: map[string]string{"fr": "/confidentialite/version-12", "en": "/en/privacy/version-12"}},
	{id: "privacy-v13", legal: true, date: "2026-12-09", paths: map[string]string{"fr": "/confidentialite/version-13", "en": "/en/privacy/version-13"}},
	{id: "safety-v1", legal: true, date: "2026-11-27", paths: map[string]string{"fr": "/securite/version-1", "en": "/en/safety/version-1"}},
	{id: "safety-v2", legal: true, date: "2026-11-29", paths: map[string]string{"fr": "/securite/version-2", "en": "/en/safety/version-2"}},
	{id: "safety-v3", legal: true, date: "2026-12-01", paths: map[string]string{"fr": "/securite/version-3", "en": "/en/safety/version-3"}},
	{id: "safety-v4", legal: true, date: "2026-12-03", paths: map[string]string{"fr": "/securite/version-4", "en": "/en/safety/version-4"}},
	{id: "safety-v5", legal: true, date: "2026-12-04", paths: map[string]string{"fr": "/securite/version-5", "en": "/en/safety/version-5"}},
	{id: "safety-v6", legal: true, date: "2026-12-04", paths: map[string]string{"fr": "/securite/version-6", "en": "/en/safety/version-6"}},
	{id: "safety-v7", legal: true, date: "2026-12-05", paths: map[string]string{"fr": "/securite/version-7", "en": "/en/safety/version-7"}},
	{id: "safety-v8", legal: true, date: "2026-12-07", paths: map[string]string{"fr": "/securite/version-8", "en": "/en/safety/version-8"}},
	{id: "safety-v9", legal: true, date: "2026-12-09", paths: map[string]string{"fr": "/securite/version-9", "en": "/en/safety/version-9"}},
	{id: "deletion", legal: true, paths: map[string]string{"fr": "/suppression-compte", "en": "/en/account-deletion"}},
	{id: "contact", legal: true, paths: map[string]string{"fr": "/contact", "en": "/en/contact"}},
	{id: "legal", legal: true, paths: map[string]string{"fr": "/mentions-legales", "en": "/en/legal-notice"}},
}

const notFoundID = "404"

// archiveRe : identifiant d'une version archivée (privacy-v3, terms-v8...).
var archiveRe = regexp.MustCompile(`-v\d+$`)

// isArchive : une archive reste consultable mais ne doit pas concurrencer la page en vigueur (noindex, hors plan du site).
func (p pageDef) isArchive() bool { return archiveRe.MatchString(p.id) }

// defaultAlternate : langue proposée aux moteurs de recherche pour les autres langues (hreflang x-default).
const defaultAlternate = "en"

var (
	mainNav   = []string{"home", "how", "faq", "tester", "safety", "contact"}
	footerNav = []string{"legal", "how", "faq", "privacy", "terms", "deletion", "safety", "child-safety", "contact", "tester"}
)

// aliases : adresses anciennes ou approchantes, redirigées (301).
var aliases = map[string]string{
	"/en":                    "/en/",
	"/fr":                    "/",
	"/fr/":                   "/",
	"/suppression-de-compte": "/suppression-compte",
	"/en/suppression-compte": "/en/account-deletion",
	"/en/confidentialite":    "/en/privacy",
	"/en/conditions":         "/en/terms",
	"/en/devenir-testeur":    "/en/become-a-tester",
}

var contentTypes = map[string]string{
	".css":   "text/css; charset=utf-8",
	".png":   "image/png",
	".jpg":   "image/jpeg",
	".svg":   "image/svg+xml",
	".woff2": "font/woff2",
	".webp":  "image/webp",
	".txt":   "text/plain; charset=utf-8",
}

var months = map[string][]string{
	"fr": {"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"},
	"en": {"January", "February", "March", "April", "May", "June", "July", "August", "September", "October", "November", "December"},
}

var missingMark = map[string]string{"fr": "[À REMPLIR]", "en": "[TO BE COMPLETED]"}

// longDate : « 29 novembre 2026 », « 1er décembre 2026 », « 1 December 2026 ».
func longDate(lang string, date time.Time) string {
	day := fmt.Sprintf("%d", date.Day())
	if lang == "fr" && date.Day() == 1 {
		day += "er"
	}
	return fmt.Sprintf("%s %s %d", day, months[lang][date.Month()-1], date.Year())
}

// resource : un contenu prêt à servir.
type resource struct {
	body, gz []byte
	ctype    string
	cache    string
	etag     string
	version  string // fichiers statiques : empreinte ajoutée à l'adresse (?v=)
}

// Site : toutes les réponses, calculées une fois au démarrage.
type Site struct {
	cfg      *Config
	ui       map[string]map[string]string
	pages    map[string]*resource // par adresse
	notFound map[string]*resource // par langue
}

type navItem struct {
	URL, Label string
	Current    bool
}

type alternate struct{ Lang, URL string }

type view struct {
	Lang, OtherLang, OtherURL   string
	Title, Description          string
	Canonical, ShareImage, Date string
	DateISO                     string
	Alternates                  []alternate
	MainNav, FooterNav          []navItem
	Legal, NotFound, Narrow     bool
	NoIndex                     bool
	JSONLD                      template.JS
}

const (
	cacheHTML      = "public, max-age=300, no-transform"
	cacheShort     = "public, max-age=3600"
	cacheStatic    = "public, max-age=86400"
	cacheFont      = "public, max-age=2592000"
	cacheImmutable = "public, max-age=31536000, immutable"
)

func newResource(body []byte, ctype, cache string) *resource {
	sum := sha256.Sum256(body)
	r := &resource{body: body, ctype: ctype, cache: cache, version: hex.EncodeToString(sum[:6])}
	r.etag = `W/"` + hex.EncodeToString(sum[:12]) + `"`
	if !strings.HasPrefix(ctype, "image/png") && !strings.HasPrefix(ctype, "image/jpeg") && !strings.HasPrefix(ctype, "image/webp") && ctype != "font/woff2" {
		var b bytes.Buffer
		zw, _ := gzip.NewWriterLevel(&b, gzip.BestCompression)
		_, _ = zw.Write(body)
		_ = zw.Close()
		if b.Len() < len(body) {
			r.gz = b.Bytes()
		}
	}
	return r
}

// BuildSite lit les textes et les fichiers statiques de fsys et rend toutes les pages.
func BuildSite(fsys fs.FS, cfg *Config) (*Site, error) {
	s := &Site{cfg: cfg, pages: map[string]*resource{}, notFound: map[string]*resource{}}

	raw, err := fs.ReadFile(fsys, "content/ui.json")
	if err != nil {
		return nil, err
	}
	if err := json.Unmarshal(raw, &s.ui); err != nil {
		return nil, fmt.Errorf("content/ui.json : %w", err)
	}
	for key, texts := range s.ui {
		for _, lang := range languages {
			if strings.TrimSpace(texts[lang]) == "" {
				return nil, fmt.Errorf("content/ui.json : « %s » n'a pas de texte « %s »", key, lang)
			}
		}
		if len(texts) != len(languages) {
			return nil, fmt.Errorf("content/ui.json : « %s » contient une langue inconnue", key)
		}
	}

	err = fs.WalkDir(fsys, "static", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		ctype, ok := contentTypes[path.Ext(p)]
		if !ok {
			return fmt.Errorf("%s : type de fichier non prévu", p)
		}
		body, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		if !strings.HasPrefix(ctype, "image/") && !strings.HasPrefix(ctype, "font/") {
			body = bytes.ReplaceAll(body, []byte("\r\n"), []byte("\n"))
		}
		cache := cacheStatic
		if strings.HasPrefix(ctype, "font/") {
			cache = cacheFont
		}
		s.pages["/"+p] = newResource(body, ctype, cache)
		return nil
	})
	if err != nil {
		return nil, err
	}
	// app-ads.txt : lu par les régies à la racine du site déclaré dans les magasins.
	if ads, ok := s.pages["/static/app-ads.txt"]; ok {
		s.pages["/app-ads.txt"] = ads
	}
	if icon, ok := s.pages["/static/img/favicon-32.png"]; ok {
		s.pages["/favicon.ico"] = icon
	}

	layout, err := fs.ReadFile(fsys, "content/layout.html")
	if err != nil {
		return nil, err
	}
	for _, lang := range languages {
		for _, p := range pageDefs {
			body, err := s.render(fsys, string(layout), lang, p)
			if err != nil {
				return nil, err
			}
			s.pages[p.paths[lang]] = newResource(body, "text/html; charset=utf-8", cacheHTML)
		}
		body, err := s.render(fsys, string(layout), lang, pageDef{id: notFoundID})
		if err != nil {
			return nil, err
		}
		s.notFound[lang] = newResource(body, "text/html; charset=utf-8", "no-cache, no-transform")
	}

	s.pages["/robots.txt"] = newResource([]byte("User-agent: *\nDisallow: /api/\n\nSitemap: "+cfg.Get("url_site")+"/sitemap.xml\n"),
		"text/plain; charset=utf-8", cacheShort)
	s.pages["/sitemap.xml"] = newResource(s.sitemap(), "application/xml; charset=utf-8", cacheShort)
	return s, nil
}

func pageByID(id string) (pageDef, bool) {
	for _, p := range pageDefs {
		if p.id == id {
			return p, true
		}
	}
	return pageDef{}, false
}

// pageDate : date des textes d'une page (AAAA-MM-JJ).
func (s *Site) pageDate(p pageDef) string {
	if p.date != "" {
		return p.date
	}
	return s.cfg.Get("date_textes")
}

func otherLanguage(lang string) string {
	if lang == languages[0] {
		return languages[1]
	}
	return languages[0]
}

func (s *Site) text(lang, key string) (string, error) {
	t, ok := s.ui[key]
	if !ok {
		return "", fmt.Errorf("texte inconnu dans content/ui.json : %s", key)
	}
	return t[lang], nil
}

// funcs : fonctions disponibles dans les gabarits. Une clé inconnue arrête le démarrage.
func (s *Site) funcs(lang string) template.FuncMap {
	val := func(key string) (string, error) {
		if _, ok := knownField(key); !ok {
			return "", fmt.Errorf("clé de site.conf inconnue : %s", key)
		}
		return s.cfg.Get(key), nil
	}
	return template.FuncMap{
		"t":   func(key string) (string, error) { return s.text(lang, key) },
		"val": val,
		"on": func(key string) (bool, error) {
			f, ok := knownField(key)
			if !ok || f.kind != toggle {
				return false, fmt.Errorf("interrupteur inconnu : %s", key)
			}
			return s.cfg.On(key), nil
		},
		// champ : valeur affichée (dans la langue de la page si la clé a des variantes), ou « [À REMPLIR] ».
		"champ": func(key string) (template.HTML, error) {
			if _, ok := knownField(key + "_" + lang); ok {
				key += "_" + lang
			}
			v, err := val(key)
			if err != nil {
				return "", err
			}
			if v == "" {
				return template.HTML(`<mark class="manque">` + missingMark[lang] + `</mark>`), nil
			}
			return template.HTML(html.EscapeString(v)), nil
		},
		"mail": func() template.HTML {
			e := html.EscapeString(s.cfg.Get("contact_email"))
			return template.HTML(`<a href="mailto:` + e + `">` + e + `</a>`)
		},
		"page": func(id string) (string, error) {
			p, ok := pageByID(id)
			if !ok {
				return "", fmt.Errorf("page inconnue : %s", id)
			}
			return p.paths[lang], nil
		},
		"asset": func(name string) (string, error) {
			r, ok := s.pages["/static/"+name]
			if !ok {
				return "", fmt.Errorf("fichier statique inconnu : %s", name)
			}
			return "/static/" + name + "?v=" + r.version, nil
		},
		// Cloudflare ne doit pas réécrire les adresses e-mail (il injecterait un script, bloqué par la CSP).
		"emailOff": func() template.HTML { return "<!--email_off-->" },
		"emailOn":  func() template.HTML { return "<!--/email_off-->" },
	}
}

func (s *Site) render(fsys fs.FS, layout, lang string, p pageDef) ([]byte, error) {
	name := "content/" + lang + "/" + p.id + ".html"
	content, err := fs.ReadFile(fsys, name)
	if err != nil {
		return nil, fmt.Errorf("page « %s » absente en « %s » : %w", p.id, lang, err)
	}
	crlf := strings.NewReplacer("\r\n", "\n")
	t, err := template.New("layout").Funcs(s.funcs(lang)).Parse(crlf.Replace(layout))
	if err != nil {
		return nil, fmt.Errorf("content/layout.html : %w", err)
	}
	if _, err := t.New("content").Parse(crlf.Replace(string(content))); err != nil {
		return nil, fmt.Errorf("%s : %w", name, err)
	}

	base := s.cfg.Get("url_site")
	other := otherLanguage(lang)
	iso := s.pageDate(p)
	date, err := time.Parse(time.DateOnly, iso)
	if err != nil {
		return nil, err
	}
	v := view{
		Lang: lang, OtherLang: other, Legal: p.legal, NotFound: p.id == notFoundID, Narrow: p.legal || p.text, NoIndex: p.isArchive(),
		DateISO:    iso,
		Date:       longDate(lang, date),
		ShareImage: base + "/static/img/partage.jpg",
	}
	if v.Title, err = s.text(lang, "page."+p.id+".title"); err != nil {
		return nil, err
	}
	if v.Description, err = s.text(lang, "page."+p.id+".desc"); err != nil {
		return nil, err
	}
	if v.NotFound {
		home, _ := pageByID("home")
		v.OtherURL = home.paths[other]
	} else {
		v.OtherURL = p.paths[other]
		v.Canonical = base + p.paths[lang]
		for _, l := range languages {
			v.Alternates = append(v.Alternates, alternate{l, base + p.paths[l]})
		}
		v.Alternates = append(v.Alternates, alternate{"x-default", base + p.paths[defaultAlternate]})
	}
	nav := func(ids []string) ([]navItem, error) {
		var out []navItem
		for _, id := range ids {
			d, ok := pageByID(id)
			if !ok {
				return nil, fmt.Errorf("page inconnue : %s", id)
			}
			label, err := s.text(lang, "nav."+id)
			if err != nil {
				return nil, err
			}
			out = append(out, navItem{URL: d.paths[lang], Label: label, Current: id == p.id})
		}
		return out, nil
	}
	if v.MainNav, err = nav(mainNav); err != nil {
		return nil, err
	}
	if v.FooterNav, err = nav(footerNav); err != nil {
		return nil, err
	}

	if !v.NotFound && !p.isArchive() {
		var body bytes.Buffer
		if err := t.ExecuteTemplate(&body, "content", v); err != nil {
			return nil, fmt.Errorf("%s : %w", name, err)
		}
		if v.JSONLD, err = s.structuredData(lang, p, v, body.String()); err != nil {
			return nil, fmt.Errorf("%s : %w", name, err)
		}
	}

	var out bytes.Buffer
	if err := t.ExecuteTemplate(&out, "layout", v); err != nil {
		return nil, fmt.Errorf("%s : %w", name, err)
	}
	return out.Bytes(), nil
}

func (s *Site) sitemap() []byte {
	base := s.cfg.Get("url_site")
	esc := func(v string) string {
		var b bytes.Buffer
		_ = xml.EscapeText(&b, []byte(v))
		return b.String()
	}
	var b strings.Builder
	b.WriteString(xml.Header)
	b.WriteString(`<urlset xmlns="http://www.sitemaps.org/schemas/sitemap/0.9" xmlns:xhtml="http://www.w3.org/1999/xhtml">` + "\n")
	for _, p := range pageDefs {
		if p.isArchive() {
			continue
		}
		for _, lang := range languages {
			fmt.Fprintf(&b, "  <url>\n    <loc>%s</loc>\n    <lastmod>%s</lastmod>\n", esc(base+p.paths[lang]), esc(s.pageDate(p)))
			for _, l := range languages {
				fmt.Fprintf(&b, `    <xhtml:link rel="alternate" hreflang="%s" href="%s"/>`+"\n", l, esc(base+p.paths[l]))
			}
			fmt.Fprintf(&b, `    <xhtml:link rel="alternate" hreflang="x-default" href="%s"/>`+"\n", esc(base+p.paths[defaultAlternate]))
			b.WriteString("  </url>\n")
		}
	}
	b.WriteString("</urlset>\n")
	return []byte(b.String())
}
