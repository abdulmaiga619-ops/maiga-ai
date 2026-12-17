# WhatsApp Bridge

Ce programme connecte un compte WhatsApp via WhatsApp Web et met à disposition une API locale pour envoyer un message à un numéro ou à un JID WhatsApp.

## Démarrage

Double-cliquez sur `start-whatsapp-bridge.cmd`, ou lancez depuis PowerShell dans ce dossier :

```powershell
go run .
```

Au premier démarrage, scannez le QR code affiché avec WhatsApp sur le téléphone du compte à connecter (Appareils connectés). La session est conservée dans `store/whatsapp.db`. L’historique local est conservé dans `store/messages.db`.

Après l’appairage initial, le bridge réutilise cette session. Gardez la fenêtre ouverte pour que l’API reste active ; faites `Ctrl+C` dans cette fenêtre pour l’arrêter. Ne lancez qu’une seule instance à la fois.

Par défaut, l’API écoute uniquement sur `127.0.0.1:8080`.

## Envoyer un message

Appelez `POST http://127.0.0.1:8080/api/send` avec un numéro international complet (indicatif pays, sans le `+` est préférable) et le texte :

```powershell
Invoke-RestMethod -Method Post -Uri http://127.0.0.1:8080/api/send `
  -ContentType 'application/json' `
  -Body '{"recipient":"971501234567","message":"Bonjour, voici votre suivi."}'
```

La réponse indique `success: true` si WhatsApp a accepté l’envoi. Les séparateurs courants (`+`, espaces, tirets et parenthèses) sont tolérés. Pour un groupe ou un JID, transmettez son identifiant complet, par exemple `1234567890-123456@g.us`.

Pour joindre un fichier, ajoutez `media_path` au JSON. Ce chemin est lu par le processus qui exécute le bridge. Les formats image, audio OGG, vidéo et document sont pris en charge.

## Configuration

Les variables d’environnement suivantes sont facultatives :

| Variable | Défaut | Usage |
| --- | --- | --- |
| `WHATSAPP_HOST` | `127.0.0.1` | Adresse d’écoute de l’API |
| `WHATSAPP_PORT` | `8080` | Port entre 1 et 65535 |
| `WHATSAPP_API_TOKEN` | vide | Jeton Bearer exigé pour `/api/send` et `/api/download` |

Pour écouter sur une interface autre que localhost, définissez un jeton long et aléatoire. Envoyez-le avec `Authorization: Bearer <jeton>`. L’API HTTP n’assure pas le chiffrement du trafic ; pour un accès réseau, placez-la derrière un proxy HTTPS ou un tunnel privé.

Exemple PowerShell pour une écoute sur le réseau local :

```powershell
$env:WHATSAPP_HOST = '0.0.0.0'
$env:WHATSAPP_API_TOKEN = 'remplacer-par-un-secret-long-et-aleatoire'
go run .
```

## Remarques

- Les messages partent depuis le compte WhatsApp associé au QR code. Vérifiez le destinataire et le contenu avant chaque envoi.
- Le compte doit rester connecté et l’application doit tourner pour que l’API puisse envoyer.
- Ce bridge utilise WhatsApp Web via `whatsmeow` ; ce n’est pas l’API officielle WhatsApp Business.
