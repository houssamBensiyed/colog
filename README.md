<div align="center">

# colog

**Terminal Log Colorizer & Data Redactor**

A fast, Unix-style CLI filter that colorizes log severity levels, redacts PII (IPs & Emails), and decodes integer-based IP addresses on the fly.

[![Go Reference](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go&logoColor=white)](https://go.dev/doc/)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](https://opensource.org/licenses/MIT)
[![Go Report Card](https://goreportcard.com/badge/github.com/yourusername/colog)](https://goreportcard.com/report/github.com/yourusername/colog)

</div>

---

## 📖 The Problem

When tailing logs in a terminal (e.g., `tail -f app.log` or `docker logs -f`), you're usually hit with an unreadable wall of text. Worse, if those logs contain sensitive data like IPs or emails, you might accidentally leak them into terminal history, screen recordings, or copy-paste buffers.

`colog` solves this by acting as a pipeline filter. You pipe logs into it, and it formats them for human consumption: colorizing severity levels using ANSI codes, redacting sensitive data, and optionally decoding integer-based data (like IPv4 addresses stored as 32-bit unsigned integers in databases).

## ✨ Features

- 🎨 **Colorize:** Highlights `INFO`, `WARN`, `ERROR`, and `DEBUG` using standard ANSI colors.
- 🛡️ **Redact (`--redact`):** Masks IPv4 addresses and Emails. Replaces them with `[REDACTED:IP]` and `[REDACTED:EMAIL]`. **Done entirely without regex**, using pure string manipulation and in-place pointer byte masking.
- 🧮 **Decode IP (`--decode-ip`):** Finds standalone 32-bit integers and converts them back to dotted-decimal IP strings using bitwise operators (e.g., `167772161` → `10.0.0.1`).
- ⚡ **Fast & Safe:** Uses `bufio.Scanner` with an expanded 1MB buffer to handle massive log lines without choking.
- 📦 **Zero Dependencies:** Built strictly with the Go standard library.

## 🚀 Installation

```bash
go install github.com/yourusername/colog@latest
```

Or build from source:

```bash
git clone https://github.com/yourusername/colog.git
cd colog
go build -o colog
```

## 💻 Usage

`colog` reads from standard input (`stdin`) and writes to standard output (`stdout`).

```bash
cat app.log | colog [--redact] [--decode-ip]
```

### Examples

#### 1. Colorize Only (Default)

If no flags are passed, `colog` defaults to colorizing log levels.

```bash
echo "2023-10-25T10:00:00Z INFO User logged in" | colog
```

_(INFO appears green in terminal)_

```text
2023-10-25T10:00:00Z INFO User logged in
```

#### 2. Redact Mode

Masks sensitive PII like emails and IP addresses.

```bash
echo "WARN Failed login from admin@corp.com at IP 192.168.1.50" | colog --redact
```

_(WARN appears yellow, sensitive data masked)_

```text
WARN Failed login from [REDACTED:EMAIL] at IP [REDACTED:IP]
```

#### 3. Decode IP Mode

Some databases store IPs as 32-bit integers. This decodes them back to readable IPs.

```bash
echo "ERROR DB connection from 3232235770 timed out" | colog --decode-ip
```

_(ERROR appears red, integer decoded to 192.168.1.10)_

```text
ERROR DB connection from 192.168.1.10 timed out
```

#### 4. All Flags Combined

Stack the flags to process everything at once.

```bash
echo "DEBUG Ping 167772161 for server root@internal.net" | colog --redact --decode-ip
```

_(DEBUG appears cyan, IP decoded, email redacted)_

```text
DEBUG Ping 10.0.0.1 for server [REDACTED:EMAIL]
```

## ⚙️ How It Works (Under the Hood)

This tool was built to exercise low-level Go concepts without relying on heavy libraries:

- **No Regex Redaction:** Instead of using `regexp`, `colog` scans strings byte-by-byte using `strings.Index` and rune iteration. Before discarding sensitive characters, it converts them to a `[]byte` and mutates them in-place using pointer operators (`&` and `*`) to prove memory-level control.
- **Bitwise IP Decoding:** Integer IPs are cast to a defined type (`type IPv4 uint32`). The four octets are extracted using bitwise right-shifts (`>>`) and explicit casting to `uint8`.
- **Constant Generation:** Log severity levels are mapped using `iota`, and ANSI color codes are stored as untyped string constants.
- **Pipeline Efficiency:** Uses `strings.Builder` for efficient string concatenation during transformation, ensuring zero memory churn from unnecessary string copying.

## 🤝 Contributing

Contributions are welcome! If you want to add features (like new redaction patterns or color schemes), please fork the repository and open a pull request.

1. Fork the Project
2. Create your Feature Branch (`git checkout -b feature/AmazingFeature`)
3. Commit your Changes (`git commit -m 'Add some AmazingFeature'`)
4. Push to the Branch (`git push origin feature/AmazingFeature`)
5. Open a Pull Request

## 📄 License

Distributed under the MIT License. See `LICENSE` for more information.
