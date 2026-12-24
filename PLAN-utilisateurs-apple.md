# Plan : site « page d'app » avec deux voies de téléchargement (TestFlight iPhone, Android)

Révision du 19/12/2026 (remplace le plan du 17/12). Plan seulement : aucun fichier du site modifié, aucun déploiement (mise à jour par lot). Scénario retenu : **A renforcé**.

## 1. Décisions du propriétaire intégrées

- Le site ressemble à un site d'app grand public : héro, aperçu visuel de l'app, boutons de téléchargement clairs.
- Deux voies : **iPhone via TestFlight** (lien public), **Android via Google Play** (test, ou fiche publique le jour venu).
- Honnêteté : « pas encore disponible sur l'App Store », sans date.
- Aucune mention d'Apple au sujet du dossier ni du refus ; aucun chiffre gonflé ; aucun badge App Store.
- Pas de formulaire « prévenez-moi » dans cette version (le `mailto` reste possible dans la FAQ).

## 2. État actuel (relevé)

- Accueil (`content/{fr,en}/home.html`) : héro avec un visuel illustratif généré par IA, un seul bouton « Devenir testeur » vers `/devenir-testeur` ; le téléchargement se fait sur cette page (étapes Android à 2 liens, iPhone via `lien_testflight`).
- `site.conf` : `lien_groupe_google`, `lien_test_play` (page de test Google Play), `lien_testflight` (rempli) ; build 14 distribué sur les deux plateformes. Aucun lien de fiche Play publique ni de réglage `lien_*` dédié aux boutons.
- CSP : `default-src 'none'; img-src 'self'; style-src 'self'; font-src 'self'` : aucun script, aucune image externe. Un lien sortant est une simple navigation, sans impact sur la CSP.
- Aucune capture d'écran de l'app n'est utilisée sur le site (seulement `maquette-envie.png` et le visuel IA).
- Modèle « Les Pompeurs » : **introuvable** dans le dossier (recherche sur noms de fichiers et contenus). Rien n'est supposé sur son design (voir questions de style, section 9).

## 3. Captures disponibles (lecture seule dans `ProximaS/design/stores/`)

- Captures « magasins » en français : 8 écrans (accueil, mon ciel, fiche, mon envie, envoyer un signal, signaux reçus, conversation, confidentialité), en iPhone 6.3 / 6.5 / 6.9 pouces et `play-telephone`. Captures **anglaises** : `captures-en/` pour les trois tailles iPhone seulement (pas de version Play anglaise : réutiliser l'iPhone 6.3 en EN).
- Autres : `design/ecrans/` (14 écrans de conception), `design/stores/play-image-presentation.png`, `apple-entete/entete-{fr,en}.png`, planche de marque, icône.
- Contrôle fait sur `03-fiche.png` : profil fictif (« Noa, 27 »), photo remplacée par un ciel étoilé, aucun contenu suggestif. À contrôler image par image avant publication.
- Règles 18+ pour les visuels : uniquement des écrans de l'app aux données fictives (prénoms inventés, pas de vraie photo de personne, pas d'imagerie suggestive), mention « Écrans de l'application, profils fictifs » en légende, mention « 18 ans et plus » visible près du héro et des boutons. Ne pas montrer l'écran de conversation avec du texte romantique ou intime ; garder « mon ciel », « fiche », « envie », « signaux » et « confidentialité » (ce dernier rassure). 4 à 5 captures suffisent.
- À produire : version EN des captures Android si on veut un cadre Android ; cadre de téléphone neutre (CSS ou PNG, sans logo de marque) ; redimensionnement en WebP/JPEG légers (`-640`, `-960`) pour la performance ; textes alternatifs FR/EN. Un seul fichier d'image par écran suffit, sans script.

## 4. Structure de l'accueil (version « page d'app »)

1. **Héro** : nom, slogan, chapo existant ; à droite (ou dessous sur mobile) une capture d'écran dans un cadre de téléphone ; juste dessous, le **bloc Télécharger** (section 5) et « 18 ans et plus, Europe, bêta ».
2. **Aperçu de l'app** : 4 ou 5 captures en défilement horizontal CSS (`scroll-snap`, sans JS), avec une phrase de légende chacune (ciel, fiche, envie, signaux, vie privée).
3. **Trois points forts** (cartes existantes, raccourcies) : explorer plutôt que swiper, compatibilité des deux côtés, vie privée (distance jamais exacte).
4. **Comment ça marche** en 3 étapes (installer, créer ton profil, explorer ton ciel).
5. **Bêta honnête** : ce qui existe aujourd'hui (test ouvert, Europe, 18+) et « pas disponible sur l'App Store, pas de date annoncée ».
6. **FAQ courte** (4 questions, lien vers `/faq` complète) et pied de page inchangé.

Les sections détaillées actuelles (ciel, envie, astres, etc.) descendent plus bas ou passent sur une page « Fonctionnalités » pour alléger l'accueil (décision de style à confirmer).

## 5. Bloc « Télécharger » à deux boutons

| Bouton | Lien | Texte sous le bouton (FR) |
|---|---|---|
| iPhone | `lien_testflight` | « Version de test via TestFlight. Pas encore sur l'App Store. » |
| Android | `lien_test_play` aujourd'hui ; fiche publique plus tard (`lien_google_play`) | « Version de test via Google Play. » |

- Boutons sobres, texte seul (« Tester sur iPhone », « Tester sur Android ») avec une petite icône SVG maison. Pas de badge officiel Apple ni de logo Apple (marque, et non publié). Pour Android : badge Google Play officiel seulement une fois l'app publiée sur Play ; avant, bouton texte.
- Chaque bouton n'apparaît que si son lien est rempli (réglage existant). Lien vide : texte « version iPhone pas encore proposée » (comportement actuel). Si les deux sont vides : mailto de demande de bêta (comportement actuel).
- Sous les boutons : lien « Comment ça marche ? » vers `/devenir-testeur` (parcours détaillé) et rappel « Réservé aux 18 ans et plus ».
- Pas de détection d'appareil (pas de JS) : les deux boutons sont toujours côte à côte, chacun explicite sa plateforme.

## 6. Parcours TestFlight pas à pas (page `/devenir-testeur`, public non technique)

1. **Installe l'app TestFlight** (gratuite, fournie par Apple) depuis l'App Store de ton iPhone. Lien vers la fiche TestFlight de l'App Store : uniquement un lien texte, sans badge.
2. **Reviens sur cette page et touche « Tester sur iPhone »** (ou ouvre le lien depuis ton iPhone).
3. **Touche « Accepter » puis « Installer »** dans TestFlight.
4. **Ouvre ProximaS**, crée ton profil (18 ans et plus).
5. En cas de souci : le lien ne s'ouvre pas (le copier dans Safari, vérifier iOS), version expirée (écris-nous), « bêta complète » (limite de testeurs).
Avec une petite capture pour les étapes 1 et 3 si possible (captures TestFlight à produire par le propriétaire, ou illustration schématique maison). Tout est rédigé en tutoiement, FR/EN, même structure. Android : étapes existantes (groupe Google, puis page de test Play) reformulées de la même façon.

## 7. Points TestFlight à vérifier avant publication (par le propriétaire)

- **Expiration** : un build TestFlight expire 90 jours après son envoi. Relever la date d'envoi du build actuellement derrière `lien_testflight` ; si elle approche, prévoir un nouveau build ou retirer le lien. Prévoir un rappel dans `site.conf` (commentaire daté, déjà le cas).
- **Limite** : un lien public accepte au plus **10 000 testeurs** ; à vérifier dans App Store Connect (groupe externe, lien public actif, limite réglée, si le propriétaire la fixe plus bas). Si le lien est plein ou fermé, le propriétaire vide `lien_testflight` : le site bascule seul sur « pas encore proposée ».
- Le test externe suppose que le build ait passé la revue bêta de TestFlight. À confirmer par le propriétaire, car le site ne doit proposer que ce qui est réellement installable.
- Aucun chiffre de testeurs n'est affiché sur le site, et aucun compteur ne doit être gonflé.

## 8. Mesure des clics sans traceur

- Recommandation : **ne rien ajouter sur le site**. TestFlight (App Store Connect : invitations acceptées, installations, sessions) et la Play Console donnent déjà les chiffres de chaque voie, sans traceur ni donnée personnelle côté proximas.be.
- Si le propriétaire tient à un compteur côté site : lien interne `/telecharger/iphone` et `/telecharger/android` qui incrémente un **compteur agrégé** puis redirige (302). Sans IP, sans User-Agent, sans cookie, sans journalisation, seulement un entier par lien et par jour, écrit dans `./data` (le conteneur est en lecture seule : à prévoir dans `compose.yml`). Cela ajoute du code, un état serveur, des tests et un paragraphe de confidentialité (statistiques agrégées anonymes) à faire valider. Aucun compteur n'est « déjà prévu » dans le projet : ce serait une nouveauté (compter 1,5 à 2 h). Inconvénient : un clic n'est pas une installation. Le mieux reste de s'appuyer sur les consoles des magasins.

## 9. Pages et textes à ajuster

- `home.html`, `tester.html`, `contact.html`, `ui.json` (FR/EN) : bloc Télécharger, textes « pas encore sur l'App Store » (formulation sans date, sans « bientôt », sans mention d'Apple autre que TestFlight).
- Nouvelle page `/faq` et `/en/faq` (`site.go`, sitemap, tests de parité). Questions : disponible sur iPhone ? sur Android ? pourquoi pas sur l'App Store ? (réponse factuelle : l'application est en test ; rien sur le dossier Apple) ; comment installer via TestFlight ? c'est gratuit ? 18+ et Europe ? mes données ? comment signaler un souci ?
- **Confidentialité** : le bloc « Test sur iPhone » existe déjà ; y ajouter, si le juriste le demande, que le téléchargement passe par TestFlight/Google Play (traitements d'Apple et de Google) et que **le site ne mesure pas les clics** (sauf compteur agrégé, section 8). Aucun changement si on ne compte rien, à part la mention des liens sortants.
- Date des textes (`date_textes`) et archive de version : seulement si un texte légal change.
- Données structurées (`SoftwareApplication`) : ne pas en ajouter tant que l'app n'est pas publiée. Balises `og:` : vérifier qu'elles n'annoncent pas une disponibilité App Store.
- Réglages : nouveau `lien_google_play` (fiche publique, vide aujourd'hui) en plus de `lien_test_play`, et `ios_app_store = non` seulement si on prévoit un jour le badge (non recommandé de le coder maintenant).

## 10. Point légal pour le juriste

- Les textes sont considérés validés (09/12/2026), mais la nouvelle formulation « pas encore sur l'App Store » et le parcours TestFlight sont des textes marketing, pas des clauses : une relecture rapide suffit.
- Si un compteur agrégé est retenu : mention dans la confidentialité (finalité, absence de donnée personnelle, base légale, durée).
- Visuels : confirmer que les captures (profils fictifs) ne posent aucun problème et que la mention « 18 ans et plus » est visible. Vérifier aussi que le site ne ressemble pas à une publicité visant les mineurs.

## 11. Estimation

| Étape | Contenu | Estimation |
|---|---|---|
| 0 | Vérifier : expiration et limite TestFlight, lien public, état des liens Play (propriétaire) | 0,25 h |
| 1 | Préparer les visuels : tri des captures, WebP, cadre de téléphone, alt FR/EN | 2 h |
| 2 | Refonte de l'accueil (héro, aperçu, points forts, bloc Télécharger) FR/EN + CSS + tests | 4 à 5 h |
| 3 | Page « Devenir testeur » : parcours TestFlight et Android à étapes | 1,5 h |
| 4 | FAQ FR/EN (`site.go`, sitemap, tests) | 2 h |
| 5 | Réglages `lien_google_play`, doc `README` / `site.conf` | 0,5 h |
| 6 | Compteur agrégé (facultatif) | 2 h |
| 7 | `make test`, `make docker`, captures d'écran du site, `PRESENTATION.md`, `docs/MISE_EN_LIGNE.md`, `git add` ciblé | 1 h |

Total hors étape 6 : environ **11 à 13 h**, en 2 lots (accueil + téléchargement, puis FAQ). Déploiement groupé avec le prochain lot, commandes `deploy/build-prod.sh` au moment venu.

## 12. Questions pour le propriétaire

1. **Style** (le lien du site modèle n'a pas été fourni) : lien de l'exemple « Les Pompeurs » ; garder le thème sombre étoilé actuel ou en changer ? Couleurs, typographie, ton (plus décontracté ?), un seul long défilement ou plusieurs pages ? Veux-tu garder les sections détaillées sur l'accueil ?
2. Le lien TestFlight : date d'envoi du build, lien public actif, limite réglée ?
3. Le test Android : toujours via groupe Google puis page de test Play, ou existe-t-il une fiche Play publique (ou un test ouvert) à mettre derrière le bouton ?
4. Captures : OK pour les 8 captures magasins (profils fictifs), ou d'autres écrans ? Y a-t-il une version Android EN à produire ?
5. Mesure : aucun compteur sur le site (recommandé, on lit les consoles des magasins) ou compteur agrégé anonyme ?
6. FAQ complète maintenant, ou seulement l'accueil et les textes iPhone dans un premier lot ?
7. Formulation iPhone : neutre (« pas disponible sur l'App Store ») ou engageante (« nous travaillons sur une version iPhone »), dans les deux cas sans date ?

## 13. Scénario « version web » (PWA ou site applicatif), ajouté le 19/12

Précision du propriétaire : le site de référence propose un fonctionnel utilisable sur le web (adapté mobile) **en plus** des boutons de téléchargement. Pour ProximaS : une version web utilisable (surtout pour les iPhone, en attendant l'App Store) + boutons TestFlight / Google Play. **Aucune hypothèse sur la faisabilité technique** : elle est évaluée par `spe-proximas` (côté app et API). Ce scénario s'ajoute au scénario A ; il ne le remplace pas.

### 13.1 Implications côté proximas.be (si la faisabilité est confirmée)

- **Domaine et séparation** : le site vitrine (proximas.be, 8098, sans cookie ni script) doit rester tel quel. L'application web irait sur un sous-domaine dédié (par ex. `app.proximas.be`), avec son propre service, port et déploiement. Ainsi la CSP, les cookies et les scripts de l'app ne touchent pas la vitrine. Le CORS de l'API (8096) et les origines autorisées sont à revoir.
- **CSP** : l'app web a besoin de scripts, de connexions à l'API, probablement d'images servies par l'API (photos), de polices et d'un service worker. CSP propre à ce sous-domaine, aussi fermée que possible (pas de ressource tierce, pas de `unsafe-inline`). La CSP de la vitrine ne change pas.
- **Cookies et sessions** : une connexion web impose un jeton ou un cookie de session. Cookie strictement nécessaire (HttpOnly, Secure, SameSite) : pas de bandeau de consentement, mais à décrire dans la confidentialité. Stockage local du navigateur à décrire aussi. Le principe « site sans cookie » ne vaut plus que pour la vitrine.
- **Vie privée et 18+** : textes légaux à étendre (confidentialité, conditions, sécurité) à la version web : traitement, stockage navigateur, appareils partagés, déconnexion. Retour du juriste nécessaire (nouveau canal d'accès). Mention 18+ sur la page d'entrée.
- **Vérification d'âge** : le flux actuel (âge déclaré, vérification manuelle par l'équipe) doit exister à l'identique sur le web ; une version web ne doit pas devenir un contournement de la diffusion par magasins (rappel du commentaire de `site.conf` : « la diffusion est la seule barrière »). Risque accru : indexation par les moteurs de recherche (prévoir `noindex` sur l'espace connecté), accès par des mineurs sans magasin.
- **Notifications** : sur iPhone, les notifications web ne fonctionnent que pour une PWA ajoutée à l'écran d'accueil (versions récentes d'iOS) ; sinon, aucune. À annoncer honnêtement (« moins de fonctions que l'app »), sans promesse.
- **Photos** : envoi (appareil photo ou galerie), détection d'un visage, photos privées, flou, filtres déjà gérés côté serveur ; à confirmer. Servir les photos à un navigateur change le risque de capture et de mise en cache (en-têtes `Cache-Control`, URL signées éventuelles).
- **Localisation** : la proximité est le cœur de l'app. La géolocalisation du navigateur demande un contexte HTTPS et une autorisation, elle est moins fiable en arrière-plan, et se comporte différemment sur iPhone. Précision, fréquence de mise à jour et règle « distance jamais exacte » à garder identiques.
- **Parité fonctionnelle** : décider ce que la version web contient (lecture seule ? toutes les fonctions ?). Textes légaux et FAQ doivent dire ce qui diffère de l'app.
- **Modération et sécurité** : abus par automatisation (inscriptions en masse), limitation de débit sur les routes web, captures d'écran impossibles à empêcher.
- **Magasins** : une version web n'annule ni le besoin de TestFlight/Play ni leurs règles ; prudence sur la façon de la présenter (pas de formulation qui laisse croire à une app de magasin). Ne rien écrire sur Apple ni le refus.

### 13.2 Inconnues pour `spe-proximas` (à ne pas supposer)

1. L'app est-elle en Flutter ? Un build web est-il réaliste (plugins utilisés : localisation, photos, notifications, connexion Google/Apple, achats ou pubs, stockage sécurisé) ? Quelles fonctions seraient absentes ou dégradées ?
2. L'API accepte-t-elle des clients web : authentification (jeton ou cookie), CORS, limitation de débit, empreinte d'appareil, vérification de mise à jour ?
3. Photos : envoi, détection de visage, photos privées, en-têtes de cache, URL signées ou authentifiées pour un navigateur.
4. Localisation : précision et règles côté serveur sur navigateur ; comportement hors ligne.
5. Notifications : mécanisme actuel (service de push) et possibilité du web push (iPhone : PWA installée seulement).
6. Vérification d'âge manuelle et codes d'invitation / période de test : applicables au web ? Comment empêcher le contournement ?
7. Coût de maintenance (deux clients) et charge de tests ; version minimale gérée par le serveur.
8. Où l'héberger : service séparé dans `deploy/`, port à réserver (suivant libre après 8098), même méthode (`build-prod.sh`, Docker, `read_only`).

### 13.3 Effets sur ce plan

- Le bloc Télécharger (section 5) gagne un troisième bouton « Utiliser sur le web » **seulement si** la version web existe réellement, avec le texte « version web, moins de fonctions que l'application ». Sans elle, rien ne change.
- Pas de travail côté `proximas_web` tant que `spe-proximas` n'a pas rendu son avis. Estimation côté vitrine seule : 1 à 1,5 h (bouton, textes, FAQ). L'application web elle-même relève de `spe-proximas` (projet à part, plusieurs jours à semaines selon le verdict, non chiffré ici) plus un lot légal (confidentialité, conditions, sécurité, relecture du juriste).
- Question supplémentaire pour le propriétaire : la version web est-elle voulue **avant** l'accueil refondu (elle conditionne le bouton) ou après, comme second lot ? Autorises-tu un sous-domaine `app.proximas.be` ?
