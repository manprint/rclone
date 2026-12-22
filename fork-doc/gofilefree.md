# Backend gofilefree

Il backend `gofilefree` usa [Gofile](https://gofile.io) con gli account senza Premium. Il backend `gofile`
upstream elenca le cartelle con `GET /contents/{id}`, che Gofile riserva agli account Premium
(`error-notPremium`); `gofilefree` elenca le cartelle come fa il sito, e per tutto il resto usa la stessa
API documentata (e gli stessi tipi, da `backend/gofile/api`).

La documentazione completa, in inglese e nel formato upstream, è in
[docs/content/gofilefree.md](../docs/content/gofilefree.md).

**Attenzione**: il backend dipende da come funziona il sito di Gofile, non dalla sua API documentata, e può
smettere di funzionare in qualsiasi momento; usarlo può essere contrario ai termini di servizio di Gofile.

## Configurazione

Serve il token API dell'account: su https://gofile.io, **My Profile** → **Account API token**.

```bash
rclone config        # n, nome, Storage> gofilefree, access_token> il token
```

oppure, in `rclone.conf`:

```ini
[gofile]
type = gofilefree
access_token = IL_TUO_TOKEN
```

Al primo uso rclone aggiunge `account_id` e `root_folder_id`, quindi il file deve essere scrivibile. Senza
file di configurazione: `RCLONE_GOFILEFREE_ACCESS_TOKEN=... rclone lsf :gofilefree:`.

Opzioni avanzate:

| Opzione | Default | Uso |
|---------|---------|-----|
| `root_folder_id` | automatico | Limita rclone a una cartella (ID da `rclone lsf -Fip --dirs-only gofile:`) |
| `listing_cache_time` | `1m` | Durata della cache degli elenchi e dello spazio usato (`rclone about`); `0` la disattiva |
| `pacer_min_sleep` | `2s` | Intervallo minimo tra le chiamate API, condiviso da tutti i remote `gofilefree`, anche di altri processi rclone: non abbassarlo |
| `user_agent` | Firefox 153 | User agent con cui si calcola il token del sito, usato al posto di `--user-agent` |
| `list_chunk` | `100` | Elementi per chiamata negli elenchi: il sito non chiede di più senza Premium |

## Come funziona

- **Token del sito**: il sito firma ogni elenco con l'intestazione `X-Website-Token`, calcolata da uno script
  offuscato (`https://gofile.io/js/wt.obf.js`) con un segreto che Gofile cambia periodicamente. Il backend
  scarica lo script e lo esegue in [goja](https://github.com/dop251/goja), un interprete JavaScript in Go,
  senza accesso a rete e file. Lo riscarica ogni ora e non usa mai uno script più vecchio di 6 ore, contando
  anche il tempo in cui il computer è sospeso: Gofile banna l'IP di chi usa un segreto ritirato.
- **Token rifiutato**: se Gofile risponde `error-notPremium` o `error-wrongToken` a un elenco firmato, il
  backend non fa altri elenchi per 10 minuti, invece di insistere con token che Gofile non accetta, e
  nemmeno gli altri processi rclone. Poi riscarica lo script e riprova, senza bisogno di riavviare.
- **`access_token` non valido** (per esempio resettato dal sito): anche qui Gofile risponde
  `error-wrongToken`. Il backend controlla quale dei due token è stato rifiutato: se è l'`access_token` dà
  un errore che lo dice, e gli altri remote continuano a funzionare.
- **Limiti di chiamate**: Gofile limita le chiamate API per IP e per account (circa 60 al minuto, misurato:
  i numeri non sono pubblicati) e, superato il limite, le rifiuta tutte per un minuto. Il backend fa al
  massimo una chiamata ogni 2 secondi. Dopo un `429`, o un `error-rateLimit` con qualsiasi stato HTTP,
  sospende le chiamate per 65 secondi (o per il tempo indicato da `Retry-After`, se più lungo) e poi le
  distanzia di più per un po'. Se il limite scatta di nuovo subito dopo la pausa, la pausa raddoppia; alla
  quarta volta di fila, o se la pausa supererebbe i 10 minuti, le chiamate falliscono con un errore fatale
  invece di aspettare, perché insistere può far bannare l'IP: aspettare almeno 10 minuti prima di
  riprovare. Se Gofile non risponde affatto (è quello che vede un IP bannato) le chiamate API vengono
  fatte ogni 30 secondi.
- **Upload e download** non contano per il limite delle chiamate API, ma se Gofile risponde `429` vengono
  sospesi allo stesso modo, separatamente dalle chiamate API e tra di loro.
- **Stato condiviso tra processi**: Gofile conta insieme le chiamate di tutti i programmi che usano lo
  stesso IP, quindi i processi rclone condividono nella cartella `gofilefree` della cache di rclone
  (`--cache-dir`, di solito `~/.cache/rclone/gofilefree/`) il momento della prossima chiamata, le pause, il
  token rifiutato e lo script del token, che viene scaricato una volta per tutti. Serve con i programmi che
  lanciano rclone molte volte, come RcloneBrowser che lancia un `rclone lsjson` per ogni cartella aperta.
  Nella cartella finiscono anche `account_id` e `root_folder_id` di ogni token (non il token), così non
  vengono richiesti a Gofile a ogni avvio quando rclone non può scriverli nel file di configurazione. Se la
  cartella non è scrivibile ogni processo rispetta i limiti per conto suo, e la riprova dopo 5 minuti.
- **Cache degli elenchi**: gli elenchi restano in cache per un minuto e vengono aggiornati con le modifiche
  fatte da rclone, anche quelle fatte mentre l'elenco veniva letto. Un file aggiunto da fuori compare alla
  scadenza; cercando un file che non è in un elenco letto da più di 30 secondi (per ogni pagina dell'elenco)
  rclone rilegge l'elenco, così un upload non duplica un file aggiunto da fuori. Prima di rimuovere una
  cartella rclone chiede sempre a Gofile se è vuota, con una sola chiamata. Una cartella appena creata da
  rclone è vuota e non viene elencata.
- **Elenchi di più pagine**: se la cartella cambia mentre viene letta, un file può finire in una pagina già
  letta. Il backend confronta il numero di elementi con quello dichiarato da Gofile e rilegge l'elenco, fino
  a 3 volte; se continua a cambiare dà un errore invece di un elenco incompleto.
- **Cartelle rimosse da fuori**: se una cartella è stata cancellata dal sito, rclone la ricrea quando serve.
- **Cancellazioni**: i file e le cartelle cancellati nello stesso momento vengono cancellati con una sola
  chiamata ogni 100 elementi, come fa il sito.
- **Sovrascrittura**: Gofile non sovrascrive i file: rclone carica il nuovo e cancella il vecchio. Se il
  vecchio non si può cancellare (per esempio perché l'upload è stato annullato), cancella il nuovo, così
  non restano due file con lo stesso nome.
- **Chiamate ripetute**: se Gofile non risponde alla creazione di una cartella, prima di riprovare rclone
  controlla se la cartella è stata creata lo stesso, così non ne crea due. Un elemento che una cancellazione
  ripetuta non trova più è stato cancellato dal primo tentativo.

Per fare meno chiamate:

- `--transfers 3` o meno: il sito carica al massimo 3 file alla volta.
- `--no-update-dir-modtime` se la data delle cartelle non serve: impostarla costa una chiamata per ogni
  cartella in cui è stato copiato qualcosa.
- Non usare il sito, o altri programmi con lo stesso account o lo stesso IP, mentre rclone lavora: le loro
  chiamate contano per gli stessi limiti.

## Limiti

- Gli account gratuiti hanno spazio temporaneo: i contenuti restano 10 giorni dall'ultima attività (di più se
  vengono scaricati) e al massimo 10.000 elementi. Non vanno usati per i backup. Raggiunti i 10.000 elementi
  (`error-limits`) rclone si ferma con un errore fatale, perché non si può caricare altro.
- Gofile sposta in "cold storage" i file non scaricati da troppo tempo e li restituisce solo con Premium, e
  sospende i download senza Premium dai server sovraccarichi: in entrambi i casi il download fallisce con un
  errore che lo dice. Lo stesso se Gofile manda una pagina del sito al posto del file.
- L'elenco di una cartella privata, protetta da password o scaduta è un errore. Se risultasse vuota, un `sync`
  da quella cartella svuoterebbe la destinazione.
- Niente copia lato server, link pubblici (`rclone link`) ed elenchi ricorsivi (`--fast-list`).
- Lo spostamento lato server è solo una rinomina, di un file o di una cartella, nella stessa cartella.
  Spostarli in un'altra cartella scarica e ricarica tutto.
- Con `mount` e `serve` `--dir-cache-time` deve restare sotto le 24 ore, perché i link di download scadono.

## Manutenzione

Il backend sta in file nuovi che upstream non ha (`backend/gofilefree/`, `backend/all/gofilefree.go`,
`docs/content/gofilefree.md`, `docs/data/backends/gofilefree.yaml`) e aggiunge solo righe a `go.mod` e
`go.sum`: vedi [sviluppo.md](sviluppo.md#dipendenze-in-gomod) per i conflitti in `go.mod` dopo un merge
di upstream.

I test unitari non usano la rete:

```bash
RCLONE_CONFIG=/notfound go test ./backend/gofilefree/ -run 'TestWebsiteToken|TestThrottle|TestListingCache|TestElapsed|TestSharedState|TestFake'
```

I test `TestFake*` (`fakegofile_internal_test.go`) usano un server HTTP locale al posto di Gofile, a cui
vanno tutte le richieste del backend, e un orologio finto al posto delle attese.

I test di integrazione e quelli della VFS usano un account di prova configurato come remote
`TestGoFileFree:` (con `type = gofilefree`). Fanno qualche centinaio di chiamate API: vanno lanciati uno
alla volta, lasciando qualche minuto tra uno e l'altro.

```bash
cd backend/gofilefree && go test -v -timeout 45m -run TestIntegration
cd vfs && go test -v -timeout 75m -remote TestGoFileFree:
```
