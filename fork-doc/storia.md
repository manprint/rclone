# Storia del fork

Cronologia del lavoro che ha portato al fork, dal 21 ottobre 2026. Il dettaglio di ogni passo (decisioni,
deviazioni, comandi eseguiti e risultati) è nello [stato del piano](piano/001_plan-WebdavSuperUI/STATE.md):
qui c'è il percorso e dove trovare il resto.

Ogni passo è un'unità di lavoro con un identificativo (`0.1`, `P0`, `V001`, `T-A001`, …): il commit che la
chiude ha l'identificativo nell'oggetto (`sub-phase(0.1): …`, `task(T-A001): …`) e i trailer `PEV-Plan`,
`PEV-Unit`, `PEV-Attempt` e `PEV-Result`, e la tabella "Work ledger" dello stato ne riporta modifiche ed
evidenze.

## 1. Richiesta

La [richiesta](analisi/specifiche.md): far comparire, lanciando `rclone serve webdav --addr 0.0.0.0:8000
myremote:`, l'interfaccia di superdufs con tutte le sue funzioni (upload e download di file e cartelle,
modifica, cancellazione, spostamento, selezione multipla, link diretti, player resiliente, layout mobile e
desktop). Due vincoli: mantenere tutte le opzioni e i flag di rclone, aggiungendo e non modificando, e
poter sempre unire gli aggiornamenti upstream senza conflitti.

## 2. Analisi

L'[analisi](analisi/ANALISI_WEBUI.md) ha fissato la strategia, rimasta quella del fork:

- gli asset di superdufs (`index.html`, `index.js`, `index.css`, `favicon.ico`) incorporati byte per byte
  nel binario, così si aggiornano da superdufs con uno script;
- il contratto HTTP che la pagina usa (metodi WebDAV più una dozzina di parametri come `?zip`, `?edit`,
  `?tokengen`) implementato in Go sopra la VFS di rclone: il JavaScript non sa di parlare con rclone;
- tutto il codice in file nuovi, con tre sole righe aggiunte a un file upstream e nessuna dipendenza nuova;
- flag nuovi solo con prefisso `--webui-*`; con l'interfaccia spenta il server è identico a upstream.

## 3. Piano ed esecuzione

Il [piano 001](piano/001_plan-WebdavSuperUI/overview.md) divide il lavoro in cinque fasi, con invarianti
(nessun cambiamento con l'interfaccia spenta, suite upstream verde, footprint, percorsi controllati,
autenticazione, client WebDAV invariati, asset identici) e gate di test per ogni passo. Ogni sotto-fase è
stata implementata, provata con test propri e sul binario reale, e rivista prima di chiudere la fase.

| Fase | Contenuto | Sotto-fasi | Chiusura |
|------|-----------|------------|----------|
| 0 | Fondamenta e listing | 0.1 struttura, flag e asset di superdufs; 0.2 pagina con l'elenco della VFS | `8ea53877e` |
| 1 | Operazioni dal browser, editor, ripresa | 1.1 upload, ripresa degli upload, login, spostamenti sicuri; 1.2 pagine `?edit` e `?view`, sandbox dei file attivi; 1.3 posizioni di riproduzione | `6e4a719eb` |
| 2 | Zip, ricerca, statistiche | 2.1 zip di cartelle e selezioni; 2.2 ricerca per nome e spazio disco | `4d1c84ccc` |
| 3 | Link | 3.1 link di download a scadenza; 3.2 link pubblici permanenti | `74d85c895` |
| 4 | Contratto, prove, documentazione | 4.1 blocco dell'API usata dalla pagina, smoke test su binario reale; 4.2 documentazione, script di sincronizzazione e build | `97fbecc48` |

Una sola deviazione tecnica (revisione 1.1): lo zip non usa `vfs.CreateZip`, che sbaglia i nomi delle
cartelle annidate; correggerlo avrebbe toccato un file upstream, quindi il fork costruisce l'archivio da sé
(vedi [sviluppo.md](sviluppo.md#perché-lo-zip-non-usa-vfscreatezip)).

## 4. Audit e correzioni

L'[audit V001](piano/001_plan-WebdavSuperUI/verify/verify_001_2026-10-21.md) ha ripetuto tutti i gate e
rivisto il codice: esito PASS WITH FINDINGS, tre rilievi minori, tutti risolti.

- V001-F1: i download serviti senza credenziali (token e link pubblici) non trattenevano la VFS. Corretto da
  V001-C1 (`0e09d5765`) con il test `TestPreAuthHoldsVFS`; la fase 3 è stata rivalidata (`efcb3e528`).
- V001-F2: un commit successivo alla chiusura non era registrato in un'unità; registrato.
- V001-F3: intestazione dello stato non aggiornata; aggiornata.

## 5. Build con `just` e Docker (T-A001)

`webui/justfile` e `webui/docker/Dockerfile` (`67dfded8d`): immagine Docker linux/amd64 e linux/arm64
uguale a quella upstream ma costruita senza QEMU, e binari per Linux, macOS e Windows compilati in Docker.
Vedi [build.md](build.md).

## 6. Pubblicazione su GitHub (T-A002)

Il fork è pubblicato come fork GitHub di rclone/rclone su https://github.com/manprint/rclone, ramo `main`,
che segue `master` di upstream (remote `origin` = il fork, `upstream` = rclone/rclone). Prima della
pubblicazione sono stati tolti dai file e dalla storia dei commit del fork i riferimenti a server e percorsi
privati (`1ef5d8ec5`): la storia dei soli commit del fork è stata riscritta con `git filter-repo`, i commit
upstream e la base sono rimasti identici.

## 7. CI del fork (T-A003, B-A001)

I workflow upstream girano solo in rclone/rclone e pubblicano sui server di rclone. `webui/scripts/gen-ci.py`
li copia nei workflow `fork-*.yml` (`d18d74e02`), con gli stessi test, gli stessi binari e le stesse
immagini, pubblicati negli artifact, nelle GitHub Release dei tag `vX.Y.Z-webui.N` e su
`ghcr.io/manprint/rclone`. Prima della pubblicazione i passi nuovi sono stati provati in locale: build dei
binari e release su un tag di prova, controlli del tag, footprint su `main` e su un ramo di point release,
una release di prova su `v1.75.2`.

Le stesse prove hanno trovato un difetto (B-A001, `4f9018b56`): i runner Windows estraggono i file con
`core.autocrlf=true`, che cambiava le fini riga degli asset; i test sarebbero falliti e i binari Windows
avrebbero incorporato asset diversi. Lo risolve `webui/.gitattributes`. La procedura per le point release
upstream è stata resa indipendente dai tag precedenti del fork (`b4f5c514b`).

Il 21 ottobre 2026 Actions è stato abilitato sul fork e i cinque workflow upstream disattivati. Esito del
primo run (commit `b4f5c514b`): immagini pubblicate su `ghcr.io/manprint/rclone` per le cinque piattaforme
(tag `main`, `beta`, `sha-b4f5c51`), con il pacchetto già pubblico; verdi i job `webui`, `linux`,
`linux_386`, `go1.26`, `mac_arm64`, `other_os`, `lint` e `android-all`. `mac_amd64` non è partito perché
GitHub non ha assegnato un runner macOS (capacità). `windows` ha trovato un difetto vero (B-A002): su
Windows un file aperto non si può sostituire né cancellare, e salvataggi e letture contemporanee della
stessa posizione di riproduzione fallivano. Lo risolve un lock sui file del `resumeStore`.
Nel run successivo (commit `8f56e3629`) `windows` è verde, come `mac_amd64`; `mac_arm64`, verde nel primo
run, non ha avuto un runner in tre tentativi (limite di capacità di GitHub per macOS arm64).

## 8. Documentazione in `fork-doc/` (T-A004)

Tutta la documentazione, l'analisi e il piano sono stati riuniti in questa cartella, che upstream non ha:
nessun conflitto possibile ai merge. Il piano stava prima in `docs/plans/`, dentro la cartella `docs/` di
upstream.

## 9. Prima release (T-A005, B-A003)

La prima release del fork parte dalla point release upstream v1.75.2, sul ramo `v1.75-webui` creato con la
procedura di [ci-e-release.md](ci-e-release.md#release-del-fork): le modifiche del fork applicate sul tag
upstream e la CI rigenerata dai workflow di v1.75.2.

Il primo tag, `v1.75.2-webui.1`, ha confermato i controlli del tag e la build dei binari su GitHub e ha
pubblicato le immagini, ma non la release: `lint`, che usa l'ultima versione di golangci-lint, ha segnalato
due `errcheck` in `cmd/serve/rc.go`, codice upstream di v1.75.2 corretto solo su `master`, e il job
`release` dipendeva da `lint` (B-A003). Upstream pubblica i binari dai job di build senza aspettare il lint,
quindi ora `release` aspetta solo build, Android e `webui` (`4a0c15b87` su `main`, `2fceae105` sul ramo).
Invece di spostare il tag già pubblicato si è fatta una nuova release, `v1.75.2-webui.2`; dopo la release
il tag `v1.75.2-webui.1` e la sua immagine sono stati cancellati.

Il run di `v1.75.2-webui.2` ha pubblicato al primo tentativo
[la release](https://github.com/manprint/rclone/releases/tag/v1.75.2-webui.2): 51 file, gli stessi della
release upstream v1.75.2 con la versione del fork (zip, deb e rpm per piattaforma, sorgenti, vendor,
checksum, `version.txt`), e le immagini `1.75.2-webui.2`, `1.75`, `1` e `latest` su
`ghcr.io/manprint/rclone`. I checksum corrispondono e il binario Linux scaricato stampa
`rclone v1.75.2-webui.2` e serve l'interfaccia. `lint` resta rosso sui tag di v1.75, per il codice upstream.

## 10. Docker compose per `serve webdav` (T-A006)

Su richiesta dell'utente la cartella [`docker-serve-webdav/`](../docker-serve-webdav/README.md), nella
radice del repository, avvia l'immagine `ghcr.io/manprint/rclone` in modalità `serve webdav` con Docker
Compose: `docker-compose.yml` senza valori propri, `.env.example` con tutte le variabili (flag upstream e
`--webui-*`, default ottimizzati per elenchi veloci e streaming video), un template di `rclone.conf` e una
guida che confronta anche le opzioni di superdufs con quelle del fork. Prima di crearla si è verificato che
upstream non abbia quel percorso (`master`, tag e storia), che è stato aggiunto al footprint di
`check-footprint.sh` ed escluso dal contesto del build dell'immagine del fork.

## 11. Upload senza cancellazione (T-A007)

Confrontando le opzioni di superdufs con quelle del fork (T-A006) è emerso che upload e cancellazione si
potevano spegnere solo insieme con `--read-only`. Su richiesta dell'utente `--webui-allow-delete=false`
riproduce `--allow-upload` senza `--allow-delete`: `DELETE`, `MOVE`, `PUT` su un file non vuoto e `COPY`
su una destinazione esistente rispondono `403`, la pagina nasconde cancellazione, spostamento e modifica.
Il rifiuto vale per tutti i client e non solo per i browser, perché un divieto aggirabile con un client
WebDAV non proteggerebbe nulla; con il default `true` nulla cambia. L'esistenza dei file è controllata
anche sul backend, perché con una cache degli elenchi lunga la VFS può non conoscere un file aggiunto da
fuori. Dettagli in [uso.md](uso.md#upload-senza-cancellazione).

## 12. Release `v1.75.2-webui.3`

Su richiesta dell'utente `docker-serve-webdav/` (T-A006) e `--webui-allow-delete` (T-A007) sono stati
portati sul ramo `v1.75-webui` prendendo i percorsi del fork da `main` (`6854a0c36`); `webdav.go` e la CI
generata non cambiavano. Footprint rispetto a v1.75.2, build, test con e senza interfaccia e lint dei
percorsi del fork sono passati sul ramo prima del tag (`0ac086ea8`). Il run del tag ha pubblicato al primo
tentativo [la release](https://github.com/manprint/rclone/releases/tag/v1.75.2-webui.3), con 51 file come
la precedente, e le immagini `1.75.2-webui.3`, `1.75`, `1` e `latest`: `latest` stampa
`rclone v1.75.2-webui.3` e ha `--webui-allow-delete`. `lint` è rosso solo per i due `errcheck` upstream di
`cmd/serve/rc.go` (§9).

## 13. Remote lenti o irraggiungibili (B-A004)

Un'analisi della fase di `serve` con remote che non rispondono (per esempio un upstream di `combine`) ha
trovato nell'interfaccia sette punti deboli, corretti tutti in `webui/` su richiesta dell'utente.
`--webui-allow-delete=false` lasciava passare una sovrascrittura quando il controllo di esistenza falliva
per un errore del remote: ora la rifiuta, e lo stesso fa la guardia del `MOVE`. Uno zip interrotto a metà
chiudeva la risposta come se fosse completo: ora interrompe la connessione. Gli errori del remote non
passano più all'handler upstream, che ripeteva la stessa lettura, e danno `503`/`504` invece di `500`,
`404` o `400`. La ricerca e il conteggio delle cartelle non aspettano più oltre il loro tempo una cartella
che non risponde (la ricerca lo segnala con `search_incomplete`), e le letture uguali di richieste
contemporanee sono condivise (`webui/lookup.go`). I test usano un backend che fallisce o si blocca a
comando (`webui/faulty_test.go`).

Restano i limiti della VFS upstream, documentati in
[uso.md](uso.md#remote-lenti-o-irraggiungibili): la lettura di una cartella la tiene bloccata e non si
interrompe, e il blocco risale alla cartella che la contiene, fino alla radice di un `combine`.

## 14. Profilo per remote lenti o irraggiungibili (T-A008)

Su richiesta dell'utente ("documenta bene questa cosa e proponili come default") `docker-serve-webdav`
usa un profilo che fallisce prima con un remote che non risponde: `RCLONE_CONTIMEOUT=15s`,
`RCLONE_TIMEOUT=1m`, `RCLONE_LOW_LEVEL_RETRIES=5`, oltre a `RCLONE_DIR_CACHE_TIME=1h` e
`RCLONE_VFS_CACHE_MODE=full` già presenti; `RCLONE_DISABLE_HTTP2` è proposta commentata. Un'operazione
ferma su un remote muto passa da 10-50 minuti a circa 1-5. I default di rclone non cambiano.
[uso.md](uso.md#profilo-consigliato) e il README del compose spiegano i compromessi: `--timeout` conta
anche l'attesa della risposta, quindi copie lato server e upload grandi confermati a fine salvataggio
(Nextcloud, ownCloud) vogliono `5m`, altrimenti sono ripetuti da capo; i remote con rate limit vogliono
10 tentativi; i file in attesa di upload non escono dalla cache.

## 15. Backport da upstream e VFS senza blocco della cartella (T-A009)

L'utente ha chiesto di correggere in rclone la cascata di blocchi della §13 e di portare nel fork anche
correzioni upstream non ancora unite, senza perdere la sincronizzazione senza conflitti. Il fork ora
porta queste correzioni come backport: un commit ciascuna con la sua patch in `webui/backports/`.
`check-footprint.sh` confronta il fork con la base upstream con le patch applicate, e `sync-upstream.sh`
toglie da sola una patch quando upstream la contiene identica; se upstream la unisce modificata, il
merge dà conflitto su quei file e si tiene la versione upstream ([sviluppo.md](sviluppo.md#backport-da-upstream)).

Il primo backport è una patch del fork per la VFS (`01-vfs-list-without-lock`), preparata su un ramo
dalla base upstream e da proporre per rclone/rclone#9643 seguendo le indicazioni del maintainer in #9644:
la cartella non resta bloccata mentre si legge il suo elenco, che si applica solo se la cartella non è
cambiata nel frattempo (contatore di generazione, al più 3 tentativi, poi lettura col blocco come prima);
chi ha bisogno della stessa cartella aspetta quella lettura e ne condivide risultato ed errore. Durante
la revisione un test ha trovato che una cartella dimenticata proprio alla fine di una lettura dava elenchi
vuoti a chi aspettava: corretto prima del commit. `TestParentPageWithHungChild` in `webui/faulty_test.go`
verifica dall'interfaccia che la pagina della cartella genitore non aspetti più una sottocartella appesa.

## 16. Backport di correzioni upstream per serve e mount (T-A010)

Da una ricerca sulle PR upstream aperte che rendono più robusti `serve` e `mount`, l'utente ha approvato
il backport delle cinque più utili. Ne sono entrate tre, ognuna con l'autore originale e la sua patch:
rclone/rclone#9979 (upload mai avviati mentre un file sporco continua a essere letto), #10172 (lettore
parallelo bloccato quando un flusso fallisce o la lettura è annullata) e #10127 (EOF prematuro della
sorgente preso per fine del file). I loro test falliscono senza la correzione e passano con. Due sono
rimaste fuori: #9936 (`COPY` WebDAV interrotto pubblicato come file completo) non si applica più neanche a
upstream, dopo le correzioni di sicurezza di `webdav.go`, e #9965 (download limitato alla dimensione
remota) fa fallire il test upstream `TestItemWaiterBeyondItemSize`. Vanno aggiornate upstream dai loro
autori. Una seconda ricerca sulle prestazioni non ha trovato PR con benchmark da portare; l'unico tuning
senza patch, `--disable-http2`, è proposto commentato in `docker-serve-webdav` (§14).

## 17. Release `v1.75.2-webui.4`

Su richiesta dell'utente ("nella ultima release inserisci tutto il lavoro") il ramo `v1.75-webui` ha preso
da `main` (`2e303c399`) i percorsi del fork di B-A004, T-A008, T-A009 e T-A010, e i backport rifatti su
v1.75.2 con un commit ciascuno: la patch della VFS (applicata con `--3way`; in `vfs/dir_test.go` è stato
tolto un test upstream di `master` che v1.75.2 non ha, e `vfs/dir.go` ha le stesse righe cambiate di
`main`), #9979, #10172, #10127 e in più il commit upstream `5fe99911c`, che toglie i due `errcheck` di
`cmd/serve/rc.go` per cui `lint` era rosso nelle release precedenti. Sul ramo il footprint rispetto a
v1.75.2, `golangci-lint run ./...` e i test passavano prima del push.

I push di `main` e del ramo non hanno avviato la CI: GitHub rispondeva "Actions has been disabled for
this repository" pur con Actions abilitato nelle impostazioni. Dopo che l'utente l'ha riabilitato, i run
avviati a mano su `main` e sul ramo sono stati tutti verdi, `lint` compreso. Nel run del tag GitHub non ha
assegnato i runner macOS ("The job was not acquired by Runner of type hosted"): rilanciati i due job, il
secondo tentativo è verde e ha pubblicato [la release](https://github.com/manprint/rclone/releases/tag/v1.75.2-webui.4)
con 51 file; le immagini `1.75.2-webui.4` e `latest` stampano `rclone v1.75.2-webui.4`.

## 18. Allineamento a upstream v1.76.0

Il ramo `sync/v1.76.0`, da `main` (tag di backup `backup/pre-v1.76-2026-11-07`), unisce il tag `v1.76.0`
con `UPSTREAM_REF=v1.76.0 webui/scripts/sync-upstream.sh`: merge senza conflitti (114 commit upstream),
CI del fork rigenerata, footprint OK. Lo script ha tolto il backport `02-pr9979.patch`, unito upstream in
`d1c54c4e5`; restano `01-vfs-list-without-lock`, `03-pr10172` e `04-pr10127`, che si applicano ancora.
Correzione dello script: il secondo run dei test con `RCLONE_WEBUI=false` usciva dalla cache di `go test`
(la variabile è letta in `init()`, che la cache non registra), quindi ripeteva il risultato con la UI
accesa; ora usa `-count=1`.

Le correzioni di sicurezza di v1.76.0 che toccano i server (autenticazione Basic di `lib/http` riscritta
senza `go-http-auth`, limiti del server rc, revoca dell'auth proxy entro 5 minuti) non cambiano il
contratto con la UI: `PreAuth` serve senza credenziali solo asset, link pubblici e download con token, e
token e link pubblici restano spenti con `--auth-proxy`. Prima e dopo il merge passano gli stessi test
(`go test ./webui/... ./cmd/... ./lib/... ./fs/... ./vfs/...`, anche con la UI spenta e con `-race` sulle
parti del fork), `golangci-lint`, `shellcheck` e `smoke.sh`; `TestCacheNew` (`vfs/vfscache`) e `TestRc`
(`cmd/mountlib`) sono falliti una volta sotto carico e passano rilanciati da soli.

## 19. Revisione dopo v1.76.0

- `TestPreAuthBoundaries` fissa il nuovo comportamento dell'autenticazione di v1.76.0, che accetta lo
  schema `Basic` in qualunque maiuscolo: un download con token e `Authorization: basic …` (o vuoto) passa
  all'autenticazione, che risponde `401` con credenziali sbagliate e serve il file con quelle giuste.
- La pulizia di `--webui-resume-dir` toglieva ogni `*.json` più vecchio di 30 giorni della cartella;
  ora toglie solo i file delle posizioni (`<sha256 esadecimale>.json`).
- Asset da superdufs 1.6.1 (`c84f9d1`): i comandi `curl` e `wget` copiati dalla pagina mettevano il nome
  del file tra virgolette doppie, dentro le quali una shell esegue ancora `$(…)` e gli apici inversi,
  quindi chi poteva scrivere un file sceglieva un comando eseguito da chi incollava. Ora un nome con un
  carattere che le virgolette doppie interpretano va tra apici singoli. `overlay_test.mjs` fa leggere a
  `sh` i comandi copiati per nomi ostili.
- Non corretto, perché upstream (`golang.org/x/net/webdav`, anche su `master` `82cb84b20`): `MOVE` o
  `COPY` di `serve webdav` verso una cartella che contiene la sorgente (`/a/b` su `/a`), con
  `Overwrite: T` o senza l'header, cancella la destinazione, cioè anche la sorgente, prima di spostarla;
  risponde `403` al `MOVE` e `204` alla `COPY`. La pagina non manda richieste così, solo client WebDAV.

## Commit del fork

Dal più recente, fino alla pubblicazione della CI; la base è il commit upstream `81e7372f6`. I commit
successivi sono nel ledger dello [stato del piano](piano/001_plan-WebdavSuperUI/STATE.md) e in `git log`.

| Commit | Oggetto |
|--------|---------|
| `b4f5c514b` | task(T-A003): webui: document fork releases of upstream point releases |
| `4f9018b56` | bug(B-A001): webui: keep the assets byte-identical on Windows checkouts |
| `d18d74e02` | task(T-A003): webui: add a fork CI generated from the upstream workflows |
| `1ef5d8ec5` | task(T-A002): webui: keep private references out of the published fork |
| `67dfded8d` | task(T-A001): webui: add a justfile to build the image and the binaries with docker |
| `efcb3e528` | phase(3): revalidate phase 3 after correction V001-C1 |
| `0e09d5765` | correction(V001-C1): webui: hold the VFS during downloads served before authentication |
| `3754dd8f7` | verify(V001): complete audit; PASS WITH FINDINGS, 3 minor |
| `56897460b` | webui: clarify links with --user-from-header and --client-ca |
| `97fbecc48` | phase(4): webui: final verification of the superdufs web interface |
| `f1ec54e3e` | sub-phase(4.2): webui: document the fork and add upstream sync and build scripts |
| `96508039e` | sub-phase(4.1): webui: lock the API used by the page and add an end-to-end smoke test |
| `74d85c895` | phase(3): webui: download links and public links verified |
| `479ae15f7` | sub-phase(3.2): webui: add permanent public links for chosen paths |
| `4ecb7e9b0` | sub-phase(3.1): webui: add expiring download links usable without credentials |
| `4d1c84ccc` | phase(2): close archives, search and disk stats after review |
| `f22d899cc` | sub-phase(2.2): search by name and disk usage stats |
| `4ffadf697` | sub-phase(2.1): download folders and selections as zip |
| `6e4a719eb` | phase(1): close browser operations, editor and resume after review |
| `919063055` | sub-phase(1.3): remember media playback positions |
| `9d7d967db` | sub-phase(1.2): edit and view pages, sandbox for active files |
| `94ead84fa` | sub-phase(1.1): browser uploads, append, login and safe moves |
| `8ea53877e` | phase(0): close foundations and listing after full gates and review |
| `20ae7a36b` | sub-phase(0.2): serve the superdufs page with the VFS directory listing |
| `8cf3d0524` | sub-phase(0.1): webui scaffold, flags and vendored superdufs assets |

## 19. Release `v1.76.0-webui.3`

`main` è già a `v1.77.0-DEV`: ha unito `upstream/master` (55 commit dopo `v1.76.0`) e quindi `VERSION`
vale `v1.77.0`, che upstream non ha ancora taggato. Il job `release` esige che `VERSION` sia un tag
upstream esistente, quindi su `main` un tag del fork adesso fallirebbe il controllo.

Il ramo `v1.76-webui` parte dal tag `v1.76.0` e prende lo stato di `main` prima di quel merge
(`5206e1b30`, già taggato `v1.76.0-webui.2`, CI tutta verde): l'unico commit nuovo registra la release.
Il tag `v1.76.0-webui.3` ripubblica quello stato (backport 01-11, `webui`, `docker-serve-webdav`,
`fork-doc` aggiornato) sulla release upstream v1.76.0; le novità del merge v1.77.0-DEV restano su `main`
e andranno nella prossima `v1.77.0-webui.1`.

## 20. Release `v1.76.0-webui.4`

La novità è il backend `gofilefree` ([gofilefree.md](gofilefree.md)), che usa Gofile con gli account senza
Premium. È il primo codice del fork fuori dall'interfaccia web: il footprint ammette ora anche
`backend/gofilefree/`, la sua registrazione in un file nuovo (`backend/all/gofilefree.go`), i suoi due file
in `docs/` e, in `go.mod` e `go.sum`, solo righe aggiunte (la dipendenza `github.com/dop251/goja`), così
un merge di upstream non trova mai una riga upstream cambiata.

`main` ha unito il backend e poi `upstream/master` (72 commit): due backport non si applicavano più al
nuovo codice upstream e sono stati rifatti sopra, `01-vfs-list-without-lock` (upstream aveva corretto una
data race su `Dir.modTime` nelle stesse funzioni) e `07-serve-s3-small-hosts` (test aggiunti in coda a
`backend_test.go` da entrambi i lati). `VERSION` su `main` resta `v1.77.0`, non ancora taggata upstream.

La release viene quindi dal ramo `v1.76-webui`, come `v1.76.0-webui.3`: sopra quello stato ci sono i
commit del fork arrivati su `main` dopo, presi con `git cherry-pick -x` e applicati senza conflitti (i tre
del backend, l'adattamento al footprint e due commit di script e documentazione). Non ci sono il merge di
upstream e il suo adattamento dei backport, che restano su `main` per `v1.77.0-webui.1`.

La prima CI del tag ha avuto `lint` rosso per govulncheck: `GO-2026-6974`, pubblicata dopo
`v1.76.0-webui.3`, in `go.opentelemetry.io/otel/trace` v1.45.0, la versione di upstream v1.76.0.
Upstream l'ha corretta su `master` con `597e3f31b` (otel v1.47.0), già su `main`: sul ramo è il
backport `12-otel-trace-security`, e il tag `v1.76.0-webui.4`, che non aveva ancora una release, è stato
spostato sul commit nuovo.

La CI di `main` ha poi mostrato su macOS un data race in `TestTempObjectExpiry`, test del backport
`07-serve-s3-small-hosts`: avviava il server con `w.Serve` in una goroutine e lo chiudeva senza una
richiesta che ne mostrasse l'avvio, quindi `Shutdown` poteva chiamare `Wait` sul `WaitGroup` del server
mentre `Serve` chiamava ancora `Add`. Il test ora avvia il server in modo sincrono, su `main` e sul ramo,
con la patch 07 aggiornata; il tag è stato spostato di nuovo.

## 21. Release `v1.76.0-webui.5`

Il backend `gofilefree` ([gofilefree.md](gofilefree.md)) fa meno chiamate a Gofile e si ferma prima che
Gofile banni l'IP: cancella fino a 100 elementi per chiamata, controlla che una cartella sia vuota con una
chiamata sola, tiene in cache gli elenchi in più casi e lo spazio usato. L'intervallo tra le chiamate, le
pause dopo un limite e lo script del token sono condivisi tra i processi rclone nella cache di rclone,
perché Gofile conta insieme le loro chiamate. Dopo quattro limiti di fila le chiamate falliscono con un
errore fatale invece di aspettare.

Il commit viene da `main` con `git cherry-pick -x`, applicato senza conflitti: i file del backend sono
uguali su `main` e sul ramo. I test nuovi usano un server HTTP locale al posto di Gofile; `TestIntegration`,
che usa un account vero, non è stato eseguito su questo commit.

## 22. Release `v1.76.0-webui.6`

Correzioni all'interfaccia web, trovate confrontandola con superdufs e misurando il player in Chrome e
Firefox dietro un proxy che interrompe la rete ([uso.md](uso.md), "Player e streaming").

Nel server: i file escono con `Cache-Control: no-cache`, anche dai link pubblici e con token (un browser
mostrava un file com'era prima che un altro client lo cambiasse); un `HEAD` che accetta gzip riceve la
lunghezza del file e non i 20 byte di un flusso gzip vuoto, che facevano riprendere un upload dall'offset
sbagliato (il difetto è del middleware gzip upstream, ed è corretto in `webui/` senza toccare
`webdav.go`); la cartella che non esiste ancora ha la sua pagina, dove si può caricare; un `MOVE` dal
browser crea le cartelle di destinazione; il percorso in cima alla pagina di un link pubblico parte dalla
cartella condivisa, mentre prima i suoi link portavano sopra di essa ed erano tutti `404`.

Nella pagina, con gli asset di superdufs `002fbd1`: Firefox non resta più fermo dopo un errore di rete; un
tentativo di riconnessione rimasto da un'interruzione non ricarica più un flusso che è ripartito da solo;
il player chiede al server se c'è prima di ricaricare e ricarica lo stesso URL, così buffer e cache del
browser sopravvivono all'interruzione; ritentare un upload su un file che esisteva già non accoda più al
file vecchio; la posizione salvata non dirotta più uno spostamento fatto prima che arrivasse.

Unire in un solo spostamento i clic ravvicinati sui pulsanti ±30 s è stato misurato e scartato: fa meno
richieste ma arriva più tardi alla posizione finale (1310 ms contro 1090 con cinque clic).

Il commit viene da `main` con `git cherry-pick -x`, applicato senza conflitti. I test di `webui` e di
`cmd/serve/webdav` passano sul ramo, anche a interfaccia spenta.

## 23. Release `v1.76.0-webui.7`

Asset da superdufs `01350b7`: il player video e la playlist distinguono il buffering da un errore di rete.
Danno al browser tempo per ripartire senza ricaricare il video, poi recuperano dopo circa 30 s senza
progresso del buffer o 45 s complessivi. Restano invariati il recupero dagli errori di rete espliciti e
il player audio. La base upstream resta `v1.76.0`.

## 24. Release `v1.76.0-webui.8`

Backport di aggiornamenti di sicurezza per `github.com/pkg/sftp` (`v1.13.13`) e
`golang.org/x/net` (`v0.64.0`), inclusi gli aggiornamenti di `x/crypto`, `x/sync`, `x/sys`, `x/text` e
`x/term` richiesti dal grafo dei moduli. La patch unica sostituisce i backport che toccavano entrambi
`go.mod` e `go.sum`, come richiede il controllo del footprint. Risolve le vulnerabilità GO-2026-7077,
GO-2026-7051 e GO-2026-6974 rilevate dallo scan. Il test del certificato host SFTP specifica un principal
valido, così continua a testare il rifiuto dei certificati senza principal anche con la nuova `x/crypto`.

Corretto anche il gate del job `release`: `always()` ignora i fallimenti di job non richiesti, mentre i
risultati di build, Android e WebUI restano condizioni esplicite. La base upstream resta `v1.76.0`.

## 25. Release `v1.76.1-webui.1`

Base upstream `v1.76.1` (point release su `v1.76-stable`), unita al ramo `v1.76-webui`. Porta le correzioni
di sicurezza upstream (GHSA su `rc`, `local --links`, `cache`, `config`, `lib/http`, `serve s3`,
`serve webdav`, `serve restic`, `gitannex`) e Go 1.27.5 nella CI. I backport `05` e `06` sono in
`v1.76.1` e sono stati tolti; `01` e `07` sono stati rifatti sul codice di `v1.76.1`, `12` aggiorna ora solo
`golang.org/x/{crypto,net,sync,sys,term,text}` alle versioni di `master`.

Su `main`, unito il `master` upstream (`ef60470c5`): il backport `12` (`x/net`) è stato tolto perché
`master` lo contiene. Le nuove verifiche della configurazione di upstream hanno richiesto `Written` per
`root_folder_id` e `account_id` di `gofilefree` (senza, salvarli durante l'esecuzione dà "internal error")
e `IsPath` per `webui_resume_dir`; `v1.76.1` non ha quei campi, quindi le due modifiche restano su `main`.

## 26. Release `v1.76.1-webui.2`

Asset da superdufs `e081e3c`: il player video e la playlist si accorgono di un download che non porta più
dati mentre il video riproduce ancora il buffer (il browser chiede dati, per 6 s non arriva nulla e davanti
restano meno di 20 s). Chiedono al server se c'è e ricaricano lo stesso URL dal punto attuale prima che il
buffer finisca. Succede su TIM 5G dopo circa 30 minuti, con una connessione lunga che resta aperta senza
far passare più dati. Misurato in Chrome dietro un proxy che fa lo stesso: prima `Buffering…` per circa
35 s e poi la ricarica, ora nessuna interruzione visibile. Nessun intervento su una rete lenta ma attiva.

Il commit viene da `main` con `git cherry-pick -x`, applicato senza conflitti. I test di `webui` e di
`cmd/serve/webdav` passano sul ramo e il footprint rispetto a `v1.76.1` è a posto. La base upstream resta
`v1.76.1`.

## 27. Release `v1.76.1-webui.3`

Correzioni di `gofilefree` dopo una revisione del backend, confrontato con la documentazione di Gofile e con
il codice del sito. Quelle che potevano far perdere dati: l'elenco di una cartella privata, protetta da
password o scaduta ora è un errore (risultava vuota, e un `sync` da lì avrebbe svuotato la destinazione), un
elenco di più pagine viene riletto se la cartella cambia nel frattempo, e un download che Gofile rimanda a
una pagina del sito dà un errore invece di salvare la pagina al posto del file. Un `access_token` non valido
ferma solo il suo remote, e dopo un token del sito rifiutato gli elenchi riprendono dopo 10 minuti senza
riavviare. Rinominare una cartella nello stesso posto avviene sul server. I dettagli sono in
[gofilefree.md](gofilefree.md).

Il commit viene da `main` con `git cherry-pick -x`, applicato senza conflitti. I test di `gofilefree`,
`webui` e `cmd/serve/webdav` passano sul ramo e il footprint rispetto a `v1.76.1` è a posto; la suite di
integrazione di `gofilefree` su un account gratuito vero è passata su `main`. La base upstream resta
`v1.76.1`.

## 28. Release `v1.76.1-webui.4`

Asset da superdufs `1f195f2` (1.8.3): video, audio e playlist riprendono dopo un guasto di rete con lo stesso
codice, la playlist riparte da dov'era dopo un ricaricamento, "New file" non svuota un file che esiste già e
l'editor non può salvare vuoto un file che non è riuscito a leggere e mantiene i fine riga Windows.

La pagina nuova salva e riprende le posizioni solo se `playback_resume_enabled` è vero anche nei dati delle
pagine `?view` ed `?edit`, che il fork non mandava: senza, la ripresa si sarebbe spenta senza errori e
`TestAPISurface` non se ne accorge. Il confronto dei campi è ora tra i passi di
[sviluppo.md](sviluppo.md#con-superdufs).

Provato in Chrome e Firefox con il binario del fork: ripresa (anche da un link pubblico), playlist, audio,
nuovo file, editor, link pubblici e riconnessione dopo l'arresto del server. Resta un limite di superdufs, che
c'era già: in Firefox, se la rete cade durante un `.webm`, il browser dichiara finito il video e il player non
si riconnette; con `.mp4` funziona.

Il commit viene da `main` con `git cherry-pick -x`, applicato senza conflitti. I test di `webui` e di
`cmd/serve/webdav` passano sul ramo e il footprint rispetto a `v1.76.1` è a posto. La base upstream resta
`v1.76.1`.

## 29. Release `v1.76.1-webui.5`

Asset da superdufs `14481dc` (1.9.0): le cartelle grandi si disegnano subito, "Seleziona tutto" è rapido con
migliaia di file, la colonna Resume si aggiorna mentre un video va in un'altra scheda (anche nei risultati di
una ricerca), una posizione che il player non è riuscito a chiedere è richiesta di nuovo invece di essere
sostituita dall'inizio del file, e il player audio singolo salva e riprende la sua.

La pagina nuova non salva nulla finché il server risponde `5xx` a `?resume-get`, e il fork rispondeva `500` a
una posizione illeggibile: con i soli asset quel file non avrebbe più salvato. Ora una posizione illeggibile
conta come assente. I parametri di query e i metodi non sono cambiati, quindi `TestAPISurface` non lo segnala.

Due modifiche solo del fork: le posizioni seguono i file con `MOVE` e `DELETE` di qualunque client
(`followResume`), e `?json`, link pubblici e asset sono compressi con gzip come le altre pagine.

Provato in Chrome con il binario del fork: cartella con 2400 voci, colonna Resume durante la riproduzione,
rinomina e ripresa dal nuovo nome, posizione illeggibile, ricerca.

Il commit viene da `main` con `git cherry-pick -x`, applicato senza conflitti. I test di `webui`,
`cmd/serve/webdav` (anche con la UI spenta) e `lib/http` passano sul ramo, con lo smoke test, e il footprint
rispetto a `v1.76.1` è a posto. La base upstream resta `v1.76.1`.
