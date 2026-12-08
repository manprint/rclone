# rclone con l'interfaccia web di superdufs

Questo è un fork di [rclone](https://github.com/rclone/rclone), pubblicato su
https://github.com/manprint/rclone (ramo `main`), che aggiunge a `rclone serve webdav` l'interfaccia web
di superdufs (un fork di [dufs](https://github.com/sigoden/dufs)). Un browser che apre il server vede una
pagina con navigazione, upload e download di file e cartelle, modifica dei file di testo, cancellazione,
spostamento, selezione multipla, link di download diretti, link pubblici, ricerca e un player audio e
video che si riconnette da solo, con layout per desktop e per mobile.

Aggiunge anche il backend `gofilefree`, che usa [Gofile](https://gofile.io) con gli account senza
Premium (il backend `gofile` upstream elenca le cartelle solo con Premium): vedi [gofilefree.md](gofilefree.md).

Tutto il resto di rclone è invariato: stessi comandi, stessi flag, stesso comportamento. I client WebDAV e
la riga di comando (`curl`, `wget`, il backend `webdav` di rclone) ricevono le risposte upstream, e con
`--webui=false` il server è identico a quello upstream. Fa eccezione solo `--webui-allow-delete=false`, una
scelta esplicita che vieta a tutti i client di cancellare e sovrascrivere (vedi
[uso.md](uso.md#upload-senza-cancellazione)).

```bash
rclone serve webdav --addr 0.0.0.0:8000 myremote:
```

Le release del fork hanno la versione `vX.Y.Z-webui.N` (per esempio `rclone v1.76.0-webui.1`) e le build
locali di `build.sh` e `just` il suffisso `-webui`. Le build della CI per i push su `main` (artifact e
immagini `main` e `beta` su `ghcr.io/manprint/rclone`) hanno la versione beta di upstream seguita dal ramo,
per esempio `rclone v1.76.0-beta.10633.b4f5c514b.main`.

Le release, con i binari per tutte le piattaforme di upstream, sono su
https://github.com/manprint/rclone/releases; l'immagine dell'ultima release è
`ghcr.io/manprint/rclone:latest`, quelle delle singole release `ghcr.io/manprint/rclone:X.Y.Z-webui.N`.

## Documenti

| Documento | Contenuto |
|-----------|-----------|
| [uso.md](uso.md) | Guida d'uso: avvio, flag, interfaccia, client WebDAV, ripresa della riproduzione, ricerca, link di download e pubblici, sicurezza, limiti noti |
| [serve-s3.md](serve-s3.md) | `serve s3` su host da 1 GB / 1 CPU con oggetti grandi: correzioni (backport `07-serve-s3-small-hosts`), flag consigliati per dimensione dei file, esempi dei client, backup in streaming con `rcat`, misure |
| [serve-webdav.md](serve-webdav.md) | `serve webdav` su host da 1 GB / 1 CPU: timeout dei trasferimenti lunghi (backport `08-http-progress-timeouts`), `--disable-depth-infinity` e upload interrotti (backport `09-serve-webdav-small-hosts`, `11-vfs-failed-stream-uploads`), backup in streaming con `rcat`, flag consigliati, misure |
| [serve-sftp.md](serve-sftp.md) | `serve sftp` su host da 1 GB / 1 CPU: dove va la CPU, flag del server e dei client (hash, cifrari, buffer), upload interrotti (backport `10-serve-sftp-dropped-uploads`, `11-vfs-failed-stream-uploads`), backup in streaming con `rcat`, misure |
| [gofilefree.md](gofilefree.md) | Il backend `gofilefree` per Gofile senza Premium: configurazione, come funziona, limiti, manutenzione |
| [build.md](build.md) | Build locale del binario e dell'immagine Docker (`build.sh`, `just`) |
| [../docker-serve-webdav/](../docker-serve-webdav/README.md) | Docker compose pronto per `serve webdav`: `.env` con tutte le variabili, template di `rclone.conf`, guida |
| [ci-e-release.md](ci-e-release.md) | CI del fork, binari, immagini, attivazione e procedura di release |
| [sviluppo.md](sviluppo.md) | Architettura, sincronizzazione con upstream e con superdufs, test |
| [storia.md](storia.md) | Cronologia del lavoro: richiesta, analisi, piano, fasi, audit, correzioni, pubblicazione |
| [analisi/specifiche.md](analisi/specifiche.md) | La richiesta originale |
| [analisi/ANALISI_WEBUI.md](analisi/ANALISI_WEBUI.md) | L'analisi tecnica fatta prima dello sviluppo |
| [piano/001_plan-WebdavSuperUI/](piano/001_plan-WebdavSuperUI/overview.md) | Il piano in fasi ([overview](piano/001_plan-WebdavSuperUI/overview.md), `phase_0N.md`), lo [stato di esecuzione](piano/001_plan-WebdavSuperUI/STATE.md) con evidenze e revisioni, l'[audit](piano/001_plan-WebdavSuperUI/verify/index.md) |

## Sviluppo additivo: nessun conflitto con upstream

Il fork deve poter unire ogni aggiornamento di rclone senza conflitti, quindi aggiunge e non modifica:
tutto ciò che è del fork sta in file e cartelle che upstream non ha.

| Percorso | Contenuto |
|----------|-----------|
| `webui/` | Il package Go dell'interfaccia, gli asset di superdufs, gli script, `justfile` e Docker |
| `cmd/serve/webdav/webdav_webui*.go` | Il collegamento tra `serve webdav` e il package, e i suoi test |
| `.github/workflows/fork-*.yml` | La CI del fork, generata dai workflow upstream da `webui/scripts/gen-ci.py` |
| `fork-doc/` | Questa documentazione, l'analisi e il piano |
| `docker-serve-webdav/` | Docker compose, `.env` e template di `rclone.conf` per usare l'immagine con `serve webdav` |
| `cmd/serve/webdav/webdav.go` | L'unico file upstream toccato dal codice del fork, oltre ai backport: tre righe aggiunte, marcate `// fork:webui`, nessuna riga cambiata |
| `webui/backports/*.patch` | Le correzioni upstream portate nel fork prima che upstream le unisca (backport), una patch per correzione; i file upstream che toccano sono ammessi solo se coincidono con la patch |
| `backend/gofilefree/` | Il backend `gofilefree` |
| `backend/all/gofilefree.go` | La registrazione del backend, in un file nuovo invece che in `all.go` |
| `docs/content/gofilefree.md`, `docs/data/backends/gofilefree.yaml` | La documentazione del backend in formato upstream e i suoi dati per `rclone` (senza lo yaml `fs.Register` segnala un errore interno) |
| `go.mod`, `go.sum` | Solo righe aggiunte per le dipendenze del codice del fork (`github.com/dop251/goja` per `gofilefree`), nessuna riga upstream cambiata o tolta |

Restano come upstream, tra gli altri, `Makefile`, `Dockerfile`, `.gitattributes`, i workflow in
`.github/workflows/` che non iniziano con `fork-`, il `README.md`, `backend/all/all.go` e la cartella
`docs/` tranne i due file di `gofilefree`.

`webui/scripts/check-footprint.sh` fallisce se il fork tocca un file fuori da questi percorsi, se in
`webdav.go` cambia o toglie righe o ne aggiunge più di tre, o se in `go.mod` e `go.sum` cambia o toglie una
riga upstream. Lo eseguono `webui/scripts/sync-upstream.sh` dopo ogni merge e il job `webui` della CI a ogni
push. I conflitti possibili riguardano le tre righe di `webdav.go`, se upstream cambia proprio quelle
(`rerere` ricorda la risoluzione), e le righe di `go.mod` e `go.sum` vicine a quelle aggiunte, se upstream
cambia una dipendenza accanto: vedi [sviluppo.md](sviluppo.md#con-upstream-rclone).

Le aggiunte future seguono la stessa regola: codice nuovo in `webui/`, in file nuovi `*_webui*.go` o in
package nuovi come `backend/gofilefree/`, documentazione e piani in `fork-doc/`, nessuna modifica ai file
upstream.

L'unica eccezione sono i backport: PR upstream aperte (o patch proposte a upstream) che correggono
`serve` e `mount`, portate nel fork con un commit ciascuna e registrate in `webui/backports/`. Il footprint
le conta come parte di upstream, e `sync-upstream.sh` toglie da solo quelle che upstream ha unito così
come sono. Se upstream le unisce modificate, o corregge lo stesso problema in un altro modo, il merge
dà un conflitto su quei file: si tiene il codice upstream e si cancella la patch. L'elenco e la procedura
sono in [sviluppo.md](sviluppo.md#backport-da-upstream).

## Aggiornare il fork

```bash
webui/scripts/sync-upstream.sh   # merge di upstream/master in main, rigenera la CI, controlli e test
git push origin main
```

I dettagli sono in [sviluppo.md](sviluppo.md#sincronizzazione), le release in
[ci-e-release.md](ci-e-release.md#release-del-fork).
