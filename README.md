# Directory Scanner

En letvægts directory scanner skrevet i Go. Den scanner en hjemmeside eller et lokalt miljø for kendte stier og filer ud fra en wordlist ved hjælp af samtidige requests.

![Preview](assets/Screenshot.png)

## Krav

- Go installeret
- En wordlist (`.txt` fil med én sti pr. linje)

## Brug

Kør direkte med `go run`:

```bash
go run . -d https://example.com -w wordlists/test.txt
```

Eller uden argumenter:

```bash
go run . https://example.com wordlists/test.txt
```

### Flags

| Flag | Beskrivelse | Standard |
| :--- | :--- | :--- |
| `-d` | Target URL | |
| `-w` | Sti til wordlist | |
| `-t` | Antal samtidige threads | `10` |
| `-u` | User-Agent header | `Mozilla/5.0` |
| `-o` | Gem resultater til fil | |
| `-s` | Vis også 404 resultater | `false` |

## Wordlists

Der medfølger en lille testliste i `wordlists/common.txt`.

Til større scans kan wordlists hentes her:
- [SecLists](https://github.com/danielmiessler/SecLists) (kig under `Discovery/Web-Content/`)
- [Assetnote Wordlists](https://wordlists.assetnote.io/)

Gem listen i `wordlists/` og angiv stien med `-w`.

## Eksempel på output

```text
Scanning http://127.0.0.1:8000
Wordlist: wordlists/test.txt (20 words)
Threads: 10 | User-Agent: Mozilla/5.0
--------------------------------------------------
Status: 20 / 20 scanned. Finished in 12ms.
--------------------------------------------------
200  http://127.0.0.1:8000/admin
200  http://127.0.0.1:8000/api
200  http://127.0.0.1:8000/backup
200  http://127.0.0.1:8000/config
200  http://127.0.0.1:8000/dashboard
200  http://127.0.0.1:8000/index
200  http://127.0.0.1:8000/login
200  http://127.0.0.1:8000/uploads
301  http://127.0.0.1:8000/old
302  http://127.0.0.1:8000/legacy
403  http://127.0.0.1:8000/secret
500  http://127.0.0.1:8000/error
--------------------------------------------------
Done. 8 results.
```

## Disclaimer

Brug kun værktøjet på systemer, du har tilladelse til at teste. Uautoriseret scanning kan være ulovligt.