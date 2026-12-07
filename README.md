# dupefind

Small command line tool that finds duplicate files in a folder. My downloads folder was a mess
and I wanted to know how much space the copies were taking, so I wrote this.

It only lists duplicates. It never deletes or moves anything.

## Download

Grab the file for your system from the [Releases](../../releases) page:

- `dupefind-linux-amd64` (works on Kali and most other distros)
- `dupefind-windows-amd64.exe`

On Linux make it executable first:

```
chmod +x dupefind-linux-amd64
```

## Usage

```
./dupefind-linux-amd64 -dir ~/Downloads
./dupefind-linux-amd64 -dir /home/me/Pictures -min 100000
```

On Windows:

```
dupefind-windows-amd64.exe -dir C:\Users\me\Downloads
```

| flag   | what it does                         | default |
|--------|--------------------------------------|---------|
| `-dir` | folder to scan (includes subfolders) | `.`     |
| `-min` | skip files smaller than this (bytes) | 1       |

Example output:

```
[1] 4.2 MB each, 3 copies
    /home/me/Downloads/report.pdf
    /home/me/Downloads/report (1).pdf
    /home/me/Documents/old/report.pdf

scanned 812 files, 1 duplicate groups, about 8.4 MB wasted
```

## How it works

Files are grouped by size first, then only the ones with the same size get hashed with SHA-256.
That keeps it fast on big folders since most files never need to be read.

## Build it yourself

You need Go 1.21 or newer.

```
go build -o dupefind .
```

## Notes

- Files it can't read (permissions etc.) are skipped silently.
- Symlinks are ignored.

## License

MIT
