# proximas.be : le site de ProximaS

Page de présentation honnête de l'application (concept, Mon ciel, envie du moment, signaux, messagerie, sécurité, vie privée, bêta) et pages demandées par la loi et les magasins : mentions légales, confidentialité, conditions, suppression de compte, sécurité, contact et signalement. Français et anglais.

## État (01/12/2026)

- Site en ligne : textes du lot 8 et du build 3 (statut « En ligne », « Sans lendemain », visites dans Signaux, code à 6 chiffres), page « Devenir testeur ». Prêt en local, à déployer : confidentialité et sécurité pour les packs 1 à 7 et le build 4, archives `confidentialite/version-3` et `securite/version-1` (`docs/MISE_EN_LIGNE.md`, « Packs 1 à 7 du build 3 et build 4 »).
- Prêt en local, à déployer (avant l'API) : textes du 01/12 sur la connexion facultative avec Google ou Apple (confidentialité, sécurité, suppression, contact, FR et EN ; archives `confidentialite/version-4` et `securite/version-2`). `connexion_google_apple = non` : l'accueil ne la cite pas.
- Textes légaux : validés par un juriste (décision du propriétaire, 09/12/2026) ; mentions « brouillon » retirées.
- Réglages actuels (`site.conf`) : API du lot 5 déployée (suppression demandable par le web), suppression et export dans l'application annoncés, lot 7 et photos privées annoncés, lien du groupe Google des testeurs, application annoncée en français et en anglais.
- Les textes décrivent le lot 6 de l'API (visites de profil, prénom modifiable, 3 envies, délais des signaux, grille) : déployer le site après elle.
- Textes du lot « Europe, français et anglais » : publier le site après l'API correspondante (voir `docs/MISE_EN_LIGNE.md`).
- 27/11 : masquage des photos après des signalements d'âge et retrait de contenus (texte conservé) décrits (API `0c83f24` déployée).
- Lot 8 (favoris, « vu », saisie en cours, mise à jour, export élargi) : textes publiés (`lot8_serveur_deploye = oui`).
- Build 3 proposé aux testeurs sur Android et sur iPhone par lien public TestFlight (`build3_distribue = oui`, `lien_testflight` rempli : page des testeurs avec les étapes iPhone, confidentialité avec « Test sur iPhone »). `build4_distribue = oui` (03/12 : build 4 en test fermé sur Android et iPhone, confirmé par le propriétaire) : l'accueil annonce ses nouveautés. `connexion_google_apple = non` tant qu'un essai réussi sur téléphone n'est pas confirmé.
- Projet de conditions version 3 (FR et EN), non publié : `docs/PROJET_CONDITIONS_V3.md`, à faire relire par un juriste.
- Champs à remplir : `make champs`.

- 03/12 : textes des retours du 03/12 prêts en local (site à déployer juste avant l'API) : plus de limite quotidienne de message direct, message modifiable, propositions de moment, clôture sans message, carte du ciel, notifications ; archives `confidentialite/version-5` et `securite/version-3`. `build5_distribue = non`.
- 03/12 : textes du build 5 suite (retours « Une idée ? Un bug ? », likes de photo, badge « Première étoile », invitations, démarrage guidé) prêts en local ; confidentialité à publier avant ou avec l'API (migrations 0060 et 0061). Réglage `periode_de_test = oui` (à passer à « non » à la fermeture de la période de test) ; accueil et page des testeurs n'en disent rien tant que `build5_distribue = non`. Conditions inchangées.
- 03/12 : build 5 validé et en ligne (propriétaire) : `build5_distribue = oui`, l'accueil et la page des testeurs annoncent ses nouveautés et le badge « Première étoile ». `build6_distribue = non`. Mode test : les conversations entre testeurs restent ouvertes après sa fin (textes datés du 04/12, pas encore déployés).
- 04/12 : build 6 accepté sur les deux magasins, Android et iPhone (propriétaire) : `build6_distribue = oui`, plus de « pas encore distribué » sur les pages en vigueur, l'accueil cite le réglage des notifications.
- 04/12 : textes du build 7 prêts en local (participation volontaire aux tests, comptes de test fictifs retirés ; archives `/confidentialite/version-7` et `/conditions/version-3`, `build7_distribue = non`). À publier avant l'API.
- 04/12 : retours avant publication du build 7 ajoutés (photos facultatives et cadrage, badge lié à la photo principale, « Couper le signal », vocabulaire « signal », like direct, étoile bleue) ; archive `/securite/version-5`. Même publication, avant l'API.
- 04/12 : build 7 accepté sur les magasins (propriétaire) : `build7_distribue = oui`, plus de « pas encore distribué » sur les pages en vigueur, l'accueil annonce ses nouveautés et le vocabulaire « signal ».
- 05/12 : textes du build 8 prêts en local (personnes trans et affichage au choix, plusieurs photos, retrait d'un astre émis, déconnexion de tous les appareils, chemins « Mon profil » en tuiles ; archives `/confidentialite/version-8` et `/securite/version-6`, `build8_distribue = non`). À publier avant l'API.

## Pile

Go (bibliothèque standard), HTML et CSS, Docker, Cloudflared. Port 127.0.0.1:8098.

## Pistes d'amélioration

1. (Fait le 09/12/2026) textes légaux validés, bandeau « brouillon » retiré. Reste à tenir les textes à jour du fonctionnement réel.
2. Remplacer la maquette par de vraies captures de l'application (profils fictifs).
3. Visuel et icône définitifs, avec droits documentés ; police en WOFF2 pour alléger la page.
4. Ajouter les liens des magasins quand l'application y sera publiée.
5. Page d'aide (questions fréquentes) si les mêmes demandes reviennent à l'adresse de contact.
6. Autres langues : ajouter la langue dans `config.go`, `ui.json`, `content/<langue>/` et les adresses dans `site.go`.
