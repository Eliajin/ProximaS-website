# proximas_web : le site proximas.be

Site de présentation de ProximaS (application de rencontres de proximité, 18+) : une page d'accueil, une page « Devenir testeur » et les pages légales, en français et en anglais. Petit serveur Go (bibliothèque standard seulement) qui rend toutes les pages au démarrage et les sert depuis la mémoire. Ni base de données, ni secret, ni script, ni cookie, ni ressource externe.

Les textes légaux sont **validés par un juriste** (décision du propriétaire, 09/12/2026) : plus aucune mention « brouillon » ni « à valider ». Ils doivent toujours décrire le fonctionnement réel de l'application.

## Pages

| Page | Français | Anglais |
|---|---|---|
| Présentation | `/` | `/en/` |
| Comment ça marche | `/comment-ca-marche` | `/en/how-it-works` |
| FAQ | `/faq` | `/en/faq` |
| Devenir testeur | `/devenir-testeur` | `/en/become-a-tester` |
| Sécurité | `/securite` | `/en/safety` |
| Normes de sécurité des enfants (Google Play) | `/securite-enfants` | `/en/child-safety` |
| Confidentialité | `/confidentialite` | `/en/privacy` |
| Conditions | `/conditions` | `/en/terms` |
| Suppression de compte | `/suppression-compte` | `/en/account-deletion` |
| Contact et signalement | `/contact` | `/en/contact` |
| Mentions légales | `/mentions-legales` | `/en/legal-notice` |
| Archive : anciennes conditions | `/conditions/version-1` | `/en/terms/version-1` |
| Archive : ancienne confidentialité (avant le 26/11) | `/confidentialite/version-1` | `/en/privacy/version-1` |
| Archive : confidentialité du 27/11 avant le build 3 | `/confidentialite/version-2` | `/en/privacy/version-2` |
| Archive : confidentialité du 27/11 avant les packs 1 à 7 | `/confidentialite/version-3` | `/en/privacy/version-3` |
| Archive : sécurité du 27/11 avant les packs 1 à 7 | `/securite/version-1` | `/en/safety/version-1` |
| Archive : confidentialité du 29/11 avant la connexion Google ou Apple | `/confidentialite/version-4` | `/en/privacy/version-4` |
| Archive : confidentialité du 01/12 avant les retours du 03/12 | `/confidentialite/version-5` | `/en/privacy/version-5` |
| Archive : sécurité du 01/12 avant les retours du 03/12 | `/securite/version-3` | `/en/safety/version-3` |
| Archive : confidentialité du 03/12 avant la photo principale | `/confidentialite/version-6` | `/en/privacy/version-6` |
| Archive : conditions du 27/11 avant la photo principale | `/conditions/version-2` | `/en/terms/version-2` |
| Archive : sécurité du 03/12 avant les notifications détaillées | `/securite/version-4` | `/en/safety/version-4` |
| Archive : confidentialité du 04/12 avant la participation aux tests | `/confidentialite/version-7` | `/en/privacy/version-7` |
| Archive : conditions du 04/12 avant la participation aux tests | `/conditions/version-3` | `/en/terms/version-3` |
| Archive : sécurité du 04/12 avant le build 7 | `/securite/version-5` | `/en/safety/version-5` |
| Archive : sécurité du 29/11 avant la connexion Google ou Apple | `/securite/version-2` | `/en/safety/version-2` |
| Archive : confidentialité du 04/12 avant les personnes trans et le build 8 | `/confidentialite/version-8` | `/en/privacy/version-8` |
| Archive : sécurité du 04/12 avant le build 8 | `/securite/version-6` | `/en/safety/version-6` |
| Archive : confidentialité du 05/12 avant la publicité | `/confidentialite/version-9` | `/en/privacy/version-9` |
| Archive : sécurité du 05/12 avant la publicité | `/securite/version-7` | `/en/safety/version-7` |
| Archive : conditions du 04/12 avant la publicité | `/conditions/version-4` | `/en/terms/version-4` |
| Archive : confidentialité du 07/12 avant la correction sur l'ordre de Mon ciel | `/confidentialite/version-10` | `/en/privacy/version-10` |
| Archive : conditions du 07/12 avant la correction sur le classement | `/conditions/version-5` | `/en/terms/version-5` |
| Archive : conditions du 08/12 avant la mise à jour sur les astres | `/conditions/version-6` | `/en/terms/version-6` |
| Archive : confidentialité du 08/12 avant la mise à jour sur les astres | `/confidentialite/version-11` | `/en/privacy/version-11` |
| Archive : sécurité du 07/12 avant la mise à jour sur les astres | `/securite/version-8` | `/en/safety/version-8` |
| Archive : conditions du 08/12 avant le retrait des mentions « brouillon » | `/conditions/version-7` | `/en/terms/version-7` |
| Archive : confidentialité du 08/12 avant le retrait des mentions « brouillon » | `/confidentialite/version-12` | `/en/privacy/version-12` |
| Archive : conditions du 09/12 avant la vérification de l'âge à la main | `/conditions/version-8` | `/en/terms/version-8` |
| Archive : confidentialité du 09/12 avant la vérification de l'âge à la main | `/confidentialite/version-13` | `/en/privacy/version-13` |
| Archive : sécurité du 09/12 avant la vérification de l'âge à la main | `/securite/version-9` | `/en/safety/version-9` |

Aussi : `/app-ads.txt` (ligne de l'éditeur AdMob, fichier `static/app-ads.txt`), 404 dans les deux langues, `/robots.txt`, `/sitemap.xml`, `/api/health`. Les adresses françaises sont utilisées par l'application et les magasins : **ne pas les changer**. Aucune redirection selon la langue ou le pays du visiteur.

## Référencement (SEO) : ce qui est en place

- Chaque page : `title` et description uniques, `canonical`, `hreflang` fr / en / x-default (réciproques), Open Graph et Twitter (image 1200 x 630), `robots` `index, follow, max-image-preview:large`. Les archives (`-vN`) : `noindex, follow`, absentes du plan du site.
- Données structurées JSON-LD (`seo.go`, blocs `application/ld+json` : des données, pas des scripts exécutables) : Organization et WebSite (accueil), BreadcrumbList (pages intérieures), FAQPage (page FAQ, générée à partir des questions visibles : `<details class="faq">` avec `<summary>` et `<div class="rep">`). Pas de MobileApplication tant que l'application n'est dans aucun magasin. `TestSearchEngineMarkup` vérifie le tout.
- Images : JPEG en repli et WebP dans `<picture>` (accueil). Régénérer les WebP après un changement de capture : `python -c "from PIL import Image; import glob; [Image.open(f).convert('RGB').save(f[:-4]+'.webp','WEBP',quality=80,method=6) for f in glob.glob('static/img/app-*.jpg')+glob.glob('static/img/visuel-*.jpg')]"`. Police : sous-ensemble latin en WOFF2 (`fonttools`, `pyftsubset`), préchargée.
- Pages de contenu : `how` (comment ça marche) et `faq`. Toute question de la FAQ doit rester vraie : la relire quand l'application change. La version web (`app.proximas.be`) est `noindex` de son côté : ne jamais la mettre dans le plan du site.

## Commandes

| Commande | Effet |
|---|---|
| `make dev` | site local sur http://127.0.0.1:8098 (relancer après une modification) |
| `make champs` | liste les champs de `site.conf` encore vides |
| `make test` | format, `go vet`, tests Go, tests de `build-prod.sh`, champs manquants |
| `make docker` | build de production dans Docker, puis essai du conteneur sur 127.0.0.1:18098 |
| `make clean` | supprime `out/` |

Sans make : `go run . serve` (avec `LISTEN_ADDR=127.0.0.1:8098`), `go run . champs` (`--strict` : échoue s'il manque un champ obligatoire), `go test ./...`.

## Remplir et régler : `site.conf`

**Un seul fichier**, commenté ligne par ligne. Il contient l'identité de l'éditeur, l'hébergeur, la zone de lancement, les liens de la bêta et l'état réel de l'application (suppression, export, relecture des messages, langue de l'app). Un champ obligatoire vide s'affiche « [À REMPLIR] » / « [TO BE COMPLETED] » ; un champ facultatif vide est masqué. Le fichier est intégré au binaire : modifier, commit, push, déployer. Son contenu est public.

Les liens `lien_groupe_google` et `lien_testflight` font apparaître sur l'accueil les boutons « Devenir testeur » (et le statut passe de « Bêta fermée » à « Bêta en cours »). La page « Devenir testeur » montre les deux étapes Android seulement si `lien_groupe_google` **et** `lien_test_play` sont remplis, et le bloc iPhone avec lien seulement si `lien_testflight` l'est (la confidentialité décrit alors aussi le test par TestFlight). Aucun formulaire : tout se passe chez Google ou Apple.

Accueil « page d'app » (lot 1 du plan `PLAN-utilisateurs-apple.md`, 19/12/2026) : bloc « Essayer la version de test » à deux boutons, chacun présent seulement si son lien est rempli. « Tester sur iPhone » mène à `lien_testflight` (texte : version de test via TestFlight, pas encore sur l'App Store, sans date) ; « Tester sur Android » mène à `/devenir-testeur#android` (il faut d'abord rejoindre le groupe Google) et exige `lien_groupe_google` **et** `lien_test_play`. Aucun badge de magasin, aucun compteur, aucun script. L'aperçu (4 captures, `static/img/app-*-{fr,en}-{360,540}.jpg`) vient de `ProximaS/design/stores/captures{,-en}/iphone-6.3` (profils fictifs), recadrées sans la barre d'onglets ni les boutons dont le libellé a changé depuis le 26/11 ; à régénérer avec `generer.py` quand l'interface aura évolué. La page des testeurs décrit le parcours TestFlight en quatre étapes. La version web (§13 du plan) n'a pas de bouton.

Le réglage `periode_de_test` (« oui » tant que la période de test est ouverte au back-office de ProximaS) commande la présentation du badge « Première étoile » sur l'accueil et la page des testeurs, avec `build5_distribue = oui` ; le passer à « non » le jour où la période est fermée (`docs/MISE_EN_LIGNE.md`).

Le réglage `connexion_google_apple` (« non » par défaut, refusé sans `build4_distribue = oui`) dit que la connexion avec Google ou Apple est réellement proposée : l'accueil la cite alors, et la confidentialité, la sécurité, la suppression et le contact cessent de la décrire « quand l'application la propose ».
### Version web (navigateur) : activer et désactiver

Réglage `lien_version_web` de `site.conf` (adresse https complète, par exemple `https://app.proximas.be`). **Vide = rien ne s'affiche** (actif depuis le 24/12/2026) : ni le bouton « Ouvrir la version web » (accueil, dans le bloc « Essayer la version de test », et section « Dans ton navigateur » de la page des testeurs), ni les passages propres au navigateur de la confidentialité (§ « Version web », cookies de session `px_at`/`px_rt`, `sessionStorage`, appareil partagé, position, photos), des conditions (§ 2) et de leurs « Changements ». Aucun traceur, aucun badge de magasin, aucune mention d'Apple ni de refus. Test : `TestWebVersionFollowsLink`.

- **Activée le 24/12/2026** (`lien_version_web = https://app.proximas.be`, dates des textes au 24/12). Pas de nouvelle archive : les textes précédents (v12, v13, `terms-v7`, `terms-v8`) couvrent l'état en ligne et l'état prêt avant ce lot. Procédure d'origine : **activer** (seulement après la décision du propriétaire, quand `WEB_APP_ORIGIN` est renseigné côté API et que `app.proximas.be` répond) : 1. archiver les versions actuelles de la confidentialité et des conditions (copie dans `content/*/privacy-v14.html` et `terms-v9.html`, entrées dans `site.go`, lignes de la table des pages ci-dessus : même méthode que pour les versions précédentes) ; 2. remplir `lien_version_web` ; 3. mettre `date_textes` (et la date des conditions dans `site.go`) à la date du jour ; 4. `make test`, commit, push, `deploy/build-prod.sh`. Les ajouts portent la mention « à valider par un juriste » : la retirer quand il les a validés. Publier le site en même temps que l'ouverture de l'API.
- **Désactiver** : vider `lien_version_web`, redéployer. Tout disparaît (les archives restent consultables).


## Modifier un texte

```
content/
  layout.html          gabarit commun
  ui.json              textes courts, « fr » et « en » côte à côte (titres, descriptions, menus)
  fr/<page>.html       contenu d'une page en français
  en/<page>.html       la même page en anglais : mêmes sections, mêmes balises, mêmes identifiants
```

Règle : toute modification se fait dans les deux langues, avec la même structure. `go test` échoue si une page ou un texte manque dans une langue, si le nombre de paragraphes ou d'éléments de liste diffère, si les liens ne mènent pas aux mêmes pages ou si les nombres (durées, limites) ne sont pas les mêmes dans une section. Les tests rejouent ces contrôles avec plusieurs états de `site.conf`. La version française fait foi (mention affichée en haut des pages légales). Après un changement de texte légal : mettre à jour `date_textes`. Les conditions ont leur propre date, figée dans `site.go` (`pageDefs`) : la changer avec leur texte. Les archives sont des copies figées du HTML publié ; leurs liens vers des sections mobiles renvoient à l'archive de la même époque.

Fonctions utiles dans les pages : `{{champ "editeur_bce"}}` (valeur ou « [À REMPLIR] »), `{{val "..."}}`, `{{on "..."}}`, `{{mail}}`, `{{page "privacy"}}`, `{{asset "img/..."}}`, `{{t "..."}}`.

## Ce que disent les textes, et d'où cela vient

Les faits viennent du code et des documents de `../ProximaS` (lecture seule), état du 26/11/2026 : commit `829a73a` (lot 5, empreinte de l'adresse après soupçon de minorité, rectification, iPhone seul ; déployé) et lot 6, stagé et **non déployé** au moment de la rédaction (« A vu ton profil » et « Visiter discrètement », prénom modifiable dans l'application, jusqu'à 3 envies, signal « passé » renvoyable après 24 h, grille de Mon ciel) : **déployer l'API avant le site** (`docs/MISE_EN_LIGNE.md`). Mode invisible (26/11) : les textes décrivent la prochaine version de l'API (fiche encore ouverte par conversation ou signal en attente, aucune distance en conversation) : API avant le site. Voir aussi `docs/CONFORMITE.md`, `docs/BACKOFFICE.md` (3 bis) et `docs/REGISTRE_TRAME.md`. Lot 7 : photos privées et albums sous l'interrupteur `photos_privees`, information ou nouvelle acceptation des conditions et motif « Contenu impliquant un mineur » sous `lot7_serveur_deploye` (tous deux à « oui »). Lot « Europe, français et anglais » (commit `7440c3d`, déploiement non confirmé au 26/11) : application bilingue (`app_en_anglais`), langue et fuseau gardés sur le compte, journées à l'heure locale (distance en conversation : Bruxelles), grille de position selon la latitude, renvoi du code, images masquées au back-office quand l'âge est à vérifier : **API et nouvelle application avant le site**. Masquage des photos quand plus de 5 comptes ont un signalement d'âge en attente (`MINOR_REPORTS_TO_HIDE=6`, `internal/service/masked.go`) : déployé depuis `0c83f24`, `masquage_photos_age = oui` (27/11). Retrait d'un contenu (texte d'origine conservé avec le dossier et présent dans l'export de son auteur, hors « contenu impliquant un mineur ») : déployé depuis `0c83f24`. Lot 8 (commit `29f48f3`, déploiement non confirmé au 27/11 : favoris, « Vu » et « en train d'écrire », envois suspendus vers un compte masqué, règle des classements, vérification de mise à jour, export élargi) : sous `lot8_serveur_deploye` (« non »). Décisions du propriétaire du 26/11 : contenu sexuellement explicite interdit partout, orientation affichée sur la fiche si activée, plus de case « mesure d'audience », bêta Android et iPhone ; l'application et l'API correspondantes restent à livrer (`docs/MISE_EN_LIGNE.md`). Limites reprises par les textes : 30 photos, 5 albums, 30 envois par 24 h, vue unique 10 s, adresses 60 s, `PRIVATE_PHOTO_RETENTION_DAYS=30`. Quand l'application change (durées, prestataires, modération, publicité, vérification d'âge, langue), relire `content/*/privacy.html`, `terms.html`, `deletion.html`, `safety.html`, `contact.html` et `home.html`. Réglages de l'API dont les textes dépendent : `TEXT_FILTER_PRIVATE=off`, durées de conservation par défaut (180, 365, 730, 90, 30 et 365 jours), `SIGNALS_PER_DAY=5`, `SIGNAL_COOLDOWN_DAYS=30`, `SIGNAL_PASS_COOLDOWN_HOURS=24`, `VISIT_RETENTION_DAYS=30`. Limites écrites dans le code et reprises par les textes : 3 envies, 100 visiteurs affichés, 20 changements de prénom par 24 h.

Packs 1 à 7 du build 3 (ProximaS commit `16029e4`, textes du 28/11/2026 ; API des packs 1 à 5 déployée selon le propriétaire, packs 6 et 7 à déployer après le site ; application non distribuée) : informations de profil, « Maintenant », coups d'œil, profils masqués, « visible après mon signal », « à deux » (`service/glances.go`, `hidden.go`, `visibility.go`), messagerie (`message_delete.go`, `reactions.go`, `closing.go`), signalements et conversations passées (`report_follow.go`, `past_contacts.go`), note privée, adresses bloquées (`private_note.go`, `blocked_emails.go`), photo vérifiée (`verification*.go`), pays à risque (`risk.go`, `riskzone/countries.json`, **daté du 28/11/2026 et cité par le site**), mode voyage (`travel.go`), sorties (`events*.go`), export (`export*.go`) ; spécification : `docs/SPEC_TECHNIQUE.md` §19 à §27. Durées écrites : copie d'un message supprimé 30 jours, coup d'œil 7 jours, « Maintenant » 2 heures, conversations passées 180 jours et 5 signalements par personne sur 30 jours, selfie 14 jours, 3 essais sur 30 jours, issue sans badge 365 jours, voyage 7 jours, 3 changements par 24 heures et 75 km, sorties 24 heures à 90 jours, 2 en cours, 3 sur 30 jours, 2 signalements de comptes de 7 jours, effacement 24 heures après le début, pays à risque 10 km de marge et 100 km. À revoir quand la liste des pays change (avant le 28/05/2027) : la date écrite dans `content/*/privacy.html` et `safety.html`.

Build 4 (ProximaS commit `4e8acce`, textes du 29/11/2026 ; API à déployer après le site, application non distribuée) : « Allumer l'astre » et fin du coup d'œil (`signals.go`, `highlight.go`, `glances.go`), message direct (`direct.go`), dernière connexion arrondie (`online.go`), position avec accord (`intimate_role.go`), ordre du ciel par palier (`discovery.go`), blocage de la connexion et traces d'inscription (`sessions.go`, `pending_signups.go`), comptes de test (`testaccess.go`, `testaccounts.go`) ; spécification §28 et §29. Au 29/11, l'API en production va jusqu'au pack 7 (suivi ProximaS) ; le build 3 est distribué aux testeurs sur Android et proposé sur iPhone par lien public TestFlight (build 0.0.1 (3), indiqué par le propriétaire) : `build3_distribue = oui`, `lien_testflight` rempli. Si ce lien est vidé, le site redit la version iPhone non proposée (accueil, page des testeurs, confidentialité, sécurité, contact). Ce que l'éditeur reçoit par TestFlight (confidentialité `#testflight`) vient de la page publique d'Apple du lien d'invitation, lue le 29/11. Durées écrites : 5 nouveaux contacts directs par jour, 3 messages avant réponse, message direct de 2000 caractères, carence de 30 jours, blocage de 15 minutes après 3 mots de passe différents en 15 minutes, un avertissement par 24 heures, traces d'inscription 7 jours. Réglages de l'API dont ces textes dépendent : `DIRECT_CONTACTS_PER_DAY=5`. « Qui peut m'aborder » (tranche d'âge, envoi non remis) est aligné sur le code terminé (`approach.go`, migration 0056, `strings.dart`, `documents.json`, stagés sur `4e8acce` ; spécification §30) : conservation comme les envois remis, nom anglais « Who can approach me ». `build4_distribue = oui` depuis le 03/12 (build 4 en test fermé sur Android et iPhone, confirmé par le propriétaire) : l'accueil annonce ses nouveautés. Le dessin du ciel avec les plus proches au centre (commit `be3889c`) a été retiré par `ed9ba80`, sous le même numéro de build : les textes disent qu'il dépend de la version installée. Les conditions en vigueur emploient encore « signal » ; un **projet de version 3, non publié**, est dans `docs/PROJET_CONDITIONS_V3.md` (à faire relire ; hors du programme et de l'image, qui n'embarquent que `site.conf`, `content/` et `static/`).

Build 3 (ProximaS commit `7decb1a`, API non déployée et application non distribuée au moment de la rédaction) : statut « En ligne » (`internal/service/online.go`), envie « Sans lendemain » (`casual.go`, accord `casual_mood` v1), visites dans Signaux avec pastille, champs d'export, liens et codes des e-mails (`email_links.go`, déjà déployés avec `1ba281b`). Durées écrites : statut 15 minutes (écriture au plus toutes les 2 minutes), code à 6 chiffres 15 minutes, 5 essais par code, 10 essais par adresse et par 24 heures, lien et code long 24 heures (confirmation) ou 1 heure (mot de passe). `build3_distribue = non` ajoute « pas encore distribué ». Publier le site **avant** de déployer cette API.

Photo principale et règles des photos (textes du 04/12/2026, ProximaS base `4273415`, lot stagé non commité à la rédaction) : `imaging/face.go`, `service/mainphoto.go`, `photos.go`, migration 0063, spécification §36.3, registre 5 quater ; Détection seule, résultat oui ou non gardé avec la photo et présent dans l'export (`visage_detecte`). `build6_distribue = oui` depuis le 04/12 (à « non », il ajoute « pas encore distribué » à l'invitation et à la demande de vérification) ; publier le site **avant** de déployer cette API. Le projet de conditions v3 (`docs/PROJET_CONDITIONS_V3.md`) devra reprendre les règles des photos et prendre un autre numéro d'archive (`/conditions/version-2` est désormais pris).

Faits définitifs du 04/12 (ProximaS stagé, spécification §36.4 à §36.6, migrations 0064 à 0066, information `2026-12-photos-notifications`) : demande de vérification (1 par photo, 3 en attente, 5 sur 30 jours, 90 jours), likes (1 notification par heure, même auteur 1 par 24 h), mode test « Voir tout le monde » (voir « Participation aux tests » plus bas), sans nouvelle acceptation. Décision du 03/12 : les conversations nées de la dérogation entre testeurs restent ouvertes après sa fin, et leur paire n'est plus enregistrée (ProximaS, migration 0067, en cours à la rédaction ; l'API doit partir avec ce changement).

Notifications détaillées (par défaut) ou discrètes : `service/notifications.go`, `docs/PUSH_A_FAIRE.md` ; un appareil avec les builds 1 à 5 reste discret, sans notification de like.

Participation aux tests (build 7, textes du 04/12, ProximaS spécification §36.6, `service/participation.go`, `testtool.go`, `testers.go`, `testpair.go`, `retired_accounts.go`, migration 0068, information `2026-12-participation-tests`) : confidentialité `#mode-test` et `#essais`, conditions article 7. `build7_distribue = oui` depuis le 04/12 (à « non », il ajoute « pas encore distribué » au message de participation). Comptes de test fictifs retirés. Rôle donné par l'équipe : le site dit « avec leur accord préalable » (à valider). Journal d'administration : 730 jours (`AUDIT_RETENTION_DAYS`). **Tout retirer des textes quand l'outil sera supprimé.** Publier le site avant de déployer l'API.

Retours avant publication (build 7, textes du 04/12, ProximaS spécification §37, `service/photocrop.go`, `mute.go`, `verification.go`, migrations 0069 et 0070) : confidentialité `#cadrage`, `#sourdine`, `#photo-verifiee`, `#likes`, conditions `#photos` et article 8, sécurité, suppression, accueil. Durée et limite écrites : 30 recadrages par heure ; sourdine gardée jusqu'au retrait ou à l'effacement de la conversation ou du compte. `build7_distribue = oui` depuis le 04/12 (à « non » : réserves « pas encore distribué », accueil sans ces nouveautés). Aucune information dans l'application pour ces changements. Publier le site avant de déployer l'API.

Retours, likes et « Première étoile » (ProximaS base `8511b69`, lot stagé non commité à la rédaction, textes du 03/12) : `service/feedback.go`, `likes.go`, `first_star.go`, migrations 0060 et 0061, `mobile/lib/features/invite/`, `state/profile_guide.dart`, informations `2026-12-retours-invitations` et `2026-12-likes-premiere-etoile`. Durées et limites écrites : retour de 1000 caractères au plus, 5 par jour, 180 jours (`FEEDBACK_RETENTION_DAYS`) ; 3 dernières personnes d'un like (toutes avec les avantages premium, plafond de 100 retiré du code ProximaS).

Retours du 03/12 (ProximaS base `ed9ba80`, lot stagé non commité au moment de la rédaction ; API à déployer juste après le site, build 5 non distribué) : message direct sans limite quotidienne (`service/direct.go` ; `DIRECT_CONTACTS_PER_DAY` absent), message modifiable (`message_edit.go`), propositions de moment au choix et limitées (`meetups.go`, `meetup_quota.go`), heure des réactions plus envoyée (`reactions.go`), clôture sans message (`closing.go`), carte d'étoile (`discovery.go`), réglage des notifications retrouvé (`mobile/lib/state/push_controller.dart`, 5 comptes au plus), question jointe à la réponse sur la carte pour les versions antérieures (`client.go`) ; ces deux points encore non stagés dans ProximaS à la rédaction, migration 0058, spécification §32. Durées écrites : modification 10 minutes, 5 versions, ancien texte 30 jours, 2 propositions sur 7 jours (date gardée 7 jours), 14 jours pour choisir, 5 comptes mis de côté sur le téléphone. `build5_distribue = non` ajoute « pas encore distribué » et n'annonce rien sur l'accueil.

Connexion avec Google ou Apple (ProximaS commit `fba95ae`, textes du 01/12/2026 ; API non déployée, build 4 non distribué, fournisseurs non réglés) : `service/external.go`, `external_account.go`, `external_revoke.go`, `extauth/`, `config/signin.go`, migration 0057, `mobile/lib/features/account/identity_proof.dart` et `sign_in_screen.dart` ; guide `docs/CONNEXION_GOOGLE_APPLE.md`, registre 1 ter. Durées écrites : démarche 10 minutes, inscription 30 minutes, confirmation 5 minutes, code 15 minutes et 5 essais, révocation Apple 30 jours au plus, empreinte d'un compte banni 365 jours. Avec Google sur Android, le jeton peut contenir le nom et le lien de la photo (comportement du composant de Google, non vérifié sur un téléphone) : le serveur ne les lit pas (`extauth/token.go`). À revoir si le serveur lit d'autres champs, garde un jeton Google ou reçoit les notifications d'Apple.

Retours du 05/12 (build 8, textes du 05/12, ProximaS `09c4a2e` et lot « Afficher sur ma fiche » en cours à la rédaction ; spécification §38, `service/trans.go`, `photolinks.go`, `signals.go`, `sessions.go`, migrations 0071 à 0073, accord `trans_identity` version 2) : confidentialité `#personnes-trans`, `#retrait-emetteurs`, `#ciel-proximite`, `#securite-donnees`, `#connexion`, `#telephone`, durées et droits ; chemins « Mon profil » en quatre tuiles (confidentialité, sécurité, contact, suppression). `build8_distribue = non` ajoute « pas encore distribué » et l'accueil n'en dit rien. Durées et limites écrites : retrait d'un astre de sa liste 30 jours au plus, adresse de photo 10 minutes puis renouvelable 24 heures, 600 par heure, 2 changements de genre ou de recherche par 30 jours. Les conditions ne sont pas modifiées (article « compatibilité » et chemin « Mes consentements » à revoir à leur prochaine version). Publier le site avant de déployer l'API.

Publicités (textes du 07/12, ProximaS `c39a92c`, `service/ads.go`, `ads_ssv.go`, `market.go`, `mobile/lib/ads/`, migration 0081, « Règle définitive » de `docs/regles-pubs-et-abonnements.md`) : confidentialité `#publicites`, conditions `#publicites` (article 8), sécurité `#publicites`, accueil, normes enfants. **Pas d'interrupteur dans `site.conf`** : les textes disent « peut afficher » et « quand les publicités à récompense sont ouvertes », vrais avant comme après l'ouverture au back-office. Valeurs écrites : 10 publicités par jour (réglage du back-office : le changer oblige à changer le site), 24 heures, 3 visites et likes, 50 + 10 jusqu'à 100 profils, 3 changements de voyage, 2 partages d'envie, « Petite lumière » 5 par jour sur 3 jours, jeton 2 heures. Données lues par le SDK : pages « data disclosure » de Google (Android et iOS), lues le 07/12.

Ordre de Mon ciel et « Masquer ma distance » (textes du 08/12, ProximaS base `074a24d`, lot stagé non commité à la rédaction ; `service/discovery.go`, `orderByDistance` et `drawNearby`, réglage `sky_shuffle_m`, spécification §49, information `2026-12-ordre-mon-ciel`) : confidentialité `#ciel-proximite` et `#position`, conditions article 7, accueil. Ordre par distance entre cases d'environ 500 m, profils masqués compris ; hasard quotidien à moins de 1 km environ (réglage de 500 à 1000 m) ; au plus 10 profils à distance masquée par ciel. Sans nouvelle acceptation. Publier le site avant ou avec l'API.

## Visuels et police

| Fichier (`static/`) | Origine (`ProximaS/design/`) | Droits |
|---|---|---|
| `img/visuel-800.jpg`, `visuel-1600.jpg`, `partage.jpg` | `marque/visuel-couple-hd.png` | image générée par IA, publication autorisée par le propriétaire ; mention « générée par IA » affichée ; personnes jamais présentées comme des utilisateurs |
| `img/icone.svg`, `icone-96.png`, `icone-180.png`, `favicon-32.png` | `marque/icone.svg`, `icone-1024.png` | icône redessinée à partir d'une planche générée par IA |
| `img/maquette-envie.png` | `ecrans/07-Envie.png` | maquette, sans personne ni donnée ; légendée comme maquette |
| `fonts/Jost-Variable-latin.woff2` | police de l'application (Jost variable, sous-ensemble latin en WOFF2 : texte intact, licence inchangée, pas de nom réservé) | SIL Open Font License 1.1 (`fonts/OFL.txt`, publié et crédité) |

## Technique

- En-têtes : CSP `default-src 'none'` (images, styles et polices du site seulement), HSTS, `nosniff`, `X-Frame-Options: DENY`, `Referrer-Policy`, `Permissions-Policy`.
- Aucune requête journalisée. GET et HEAD seulement.
- `www.proximas.be` redirige (301) vers `https://proximas.be`.
- Les pages sont envoyées avec `Cache-Control: no-transform` et encadrées de `<!--email_off-->` : Cloudflare ne doit ni les réécrire ni y injecter de script.
- Fichiers statiques : adresse avec empreinte (`?v=`), cache d'un an.

## Déploiement

Sur le serveur, depuis `~/websites/generateprod/proximas_web` : `deploy/build-prod.sh` (options `--no-pull`, `--rollback`, `--restart`). Il construit et teste dans Docker, garde la version précédente (`~/websites/prod/proximas_web.prev`), copie vers `~/websites/prod/proximas_web`, lance `docker compose up -d --build` puis vérifie `/api/health`, `/` et `/confidentialite`. La prod n'est jamais remplacée par un build incomplet. Port 127.0.0.1:8098, conteneur en lecture seule, sans capacités, non root, journaux 10 Mo x 3. Le `.env` est facultatif (modèle : `deploy/env.example`) ; il n'y a pas de dossier `data/`.

Première mise en ligne et Cloudflare : `docs/MISE_EN_LIGNE.md`.
