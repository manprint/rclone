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
| `listing_cache_time` | `1m` | Durata della cache degli elenchi; `0` la disattiva |
| `pacer_min_sleep` | `2s` | Intervallo minimo tra le chiamate API, condiviso da tutti i remote `gofilefree`: non abbassarlo |
| `user_agent` | Firefox 140 | User agent con cui si calcola il token del sito, usato al posto di `--user-agent` |
| `list_chunk` | `100` | Elementi per chiamata negli elenchi: il sito non chiede di più senza Premium |

## Come funziona

- **Token del sito**: il sito firma ogni elenco con l'intestazione `X-Website-Token`, calcolata da uno script
  offuscato (`https://gofile.io/js/wt.obf.js`) con un segreto che Gofile cambia periodicamente. Il backend
  scarica lo script e lo esegue in [goja](https://github.com/dop251/goja), un interprete JavaScript in Go,
  senza accesso a rete e file. Lo riscarica ogni ora e non usa mai uno script più vecchio di 6 ore, contando
  anche il tempo in cui il computer è sospeso: Gofile banna l'IP di chi usa un segreto ritirato.
- **Token rifiutato**: se Gofile risponde `error-notPremium` a un elenco firmato, il backend non fa altri
  elenchi fino al riavvio, invece di insistere con token che Gofile non accetta.
- **Limiti di chiamate**: Gofile limita le chiamate API per IP e per account (circa 60 al minuto) e, superato
  il limite, le rifiuta tutte per un minuto. Il backend fa al massimo una chiamata ogni 2 secondi; dopo un
  `429` sospende le chiamate per 65 secondi e poi le distanzia di più per un po'. Upload e download non
  contano.
- **Cache degli elenchi**: gli elenchi restano in cache per un minuto e vengono aggiornati con le modifiche
  fatte da rclone. Un file aggiunto da fuori compare alla scadenza; cercando un file che non è in un elenco
  letto da più di 10 secondi (per ogni pagina dell'elenco) rclone rilegge l'elenco, così un upload non
  duplica un file aggiunto da fuori. Prima di rimuovere una cartella l'elenco viene sempre riletto.
- **Sovrascrittura**: Gofile non sovrascrive i file: rclone carica il nuovo e cancella il vecchio. Se il
  vecchio non si può cancellare (per esempio perché l'upload è stato annullato), cancella il nuovo, così
  non restano due file con lo stesso nome.

## Limiti

- Gli account gratuiti hanno spazio temporaneo: i contenuti restano 10 giorni dall'ultima attività (di più se
  vengono scaricati) e al massimo 10.000 elementi. Non vanno usati per i backup.
- Niente copia lato server, link pubblici (`rclone link`) ed elenchi ricorsivi (`--fast-list`).
- Lo spostamento lato server è solo una rinomina nella stessa cartella. Spostare un file in un'altra
  cartella, o rinominare una cartella, scarica e ricarica tutto.
- Con `mount` e `serve` `--dir-cache-time` deve restare sotto le 24 ore, perché i link di download scadono.

## Manutenzione

Il backend sta in file nuovi che upstream non ha (`backend/gofilefree/`, `backend/all/gofilefree.go`,
`docs/content/gofilefree.md`, `docs/data/backends/gofilefree.yaml`) e aggiunge solo righe a `go.mod` e
`go.sum`: vedi [sviluppo.md](sviluppo.md#dipendenze-in-gomod) per i conflitti in `go.mod` dopo un merge
di upstream.

I test unitari non usano la rete:

```bash
RCLONE_CONFIG=/notfound go test ./backend/gofilefree/ -run 'TestWebsiteToken|TestThrottle|TestListingCache|TestElapsed'
```

I test di integrazione e quelli della VFS usano un account di prova configurato come remote
`TestGoFileFree:` (con `type = gofilefree`). Fanno qualche centinaio di chiamate API: vanno lanciati uno
alla volta, lasciando qualche minuto tra uno e l'altro.

```bash
cd backend/gofilefree && go test -v -timeout 45m -run TestIntegration
cd vfs && go test -v -timeout 75m -remote TestGoFileFree:
```
