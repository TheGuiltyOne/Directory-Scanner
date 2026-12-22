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
```

<p style="font-family: monospace; background: #0d1117; color: #c9d1d9; padding: 12px; border-radius: 6px; line-height: 1.6;">
<span style="color: #3fb950;">200</span>&nbsp; http://127.0.0.1:8000/admin<br>
<span style="color: #3fb950;">200</span>&nbsp; http://127.0.0.1:8000/api<br>
<span style="color: #3fb950;">200</span>&nbsp; http://127.0.0.1:8000/backup<br>
<span style="color: #3fb950;">200</span>&nbsp; http://127.0.0.1:8000/config<br>
<span style="color: #3fb950;">200</span>&nbsp; http://127.0.0.1:8000/dashboard<br>
<span style="color: #3fb950;">200</span>&nbsp; http://127.0.0.1:8000/index<br>
<span style="color: #3fb950;">200</span>&nbsp; http://127.0.0.1:8000/login<br>
<span style="color: #3fb950;">200</span>&nbsp; http://127.0.0.1:8000/uploads<br>
<span style="color: #39c5cf;">301</span>&nbsp; http://127.0.0.1:8000/old<br>
<span style="color: #39c5cf;">302</span>&nbsp; http://127.0.0.1:8000/legacy<br>
<span style="color: #d29922;">403</span>&nbsp; http://127.0.0.1:8000/secret<br>
<span style="color: #f85149;">500</span>&nbsp; http://127.0.0.1:8000/error<br>
--------------------------------------------------<br>
Done. 8 results.
</p>

## Disclaimer

Brug kun værktøjet på systemer, du har tilladelse til at teste. Uautoriseret scanning kan være ulovligt.