<p align="center">
  <img src="assets/banner.png" alt="GACOR CLI for Windows Laravel and PHP development" width="100%" />
</p>

<p align="center">
  <a href="README.md">English</a> •
  <a href="README_ID.md">Bahasa Indonesia</a>
</p>

<h1 align="center">GACOR CLI</h1>

<p align="center">
  A local development environment manager for Windows, with support for Laravel projects. Switch PHP versions, run Nginx, manage MySQL/MariaDB/PostgreSQL, and set up <code>.test</code> domains, HTTPS, and Composer.
</p>


<p align="center">
  <img src="https://img.shields.io/badge/language-Go-00ADD8?logo=go&logoColor=white" alt="Go" />
  <a href="https://github.com/Abduls27/Gacor-CLI/releases/latest"><img src="https://img.shields.io/github/v/release/Abduls27/Gacor-CLI" alt="Release" /></a>
  <a href="https://github.com/Abduls27/Gacor-CLI/blob/main/LICENSE"><img src="https://img.shields.io/github/license/Abduls27/Gacor-CLI" alt="License" /></a>
</p>

## 🎯 Why GACOR?

- 🐘 **Multiple PHP versions** — install, switch, update, and remove runtimes in seconds.
- 🌐 **Nginx built in** — automatic virtual hosts for every Laravel project (`<folder>.test`).
- 🗄️ **Bring your favorite database** — MySQL, MariaDB, or PostgreSQL, with an easy switcher.
- 🧠 **Redis cache ready** — install and run a local cache with one command.
- 🔐 **Local HTTPS** — trusted certificates for `.test` domains via `mkcert`.
- 🎛️ **Interactive terminal UI** — arrow-key menus, search, and a clean status dashboard.
- 🪶 **Lightweight Go binary** — no heavy control panel, just fast Windows-native tooling.

---

## 📦 Installation

GACOR targets **Windows x64**. Open PowerShell and run:

```powershell
irm https://raw.githubusercontent.com/Abduls27/Gacor-CLI/main/install.ps1 | iex
```

The installer:

1. Downloads the latest `gacor.exe` to `%USERPROFILE%\.gacor` (or your `GACOR_HOME` directory).
2. Adds that directory to your User `PATH`.
3. Installs Composer when an active PHP runtime is available.
4. Generates an uninstaller.

> [!IMPORTANT]
> Open a **new terminal** after installation, then run `gacor`.
>
> The generated `uninstall.ps1` removes the entire install directory recursively. Back up your configuration, database data, certificates, and other files in `GACOR_HOME` before using it.

> [!NOTE]
> For Laravel/PHP projects that need HTTPS, run `gacor secure` after adding the project directory. The `.test` domain is configured when running `gacor run`. If the domain also needs HTTPS, run `gacor secure` first.

---

## 🚀 Quick Start

The commands below assume `gacor.exe` is on `PATH`. If you are running the binary directly from the project directory, prefix each command with `.\gacor.exe`.

```powershell
gacor php use                              # pick & activate PHP
gacor nginx use                            # pick & activate Nginx
gacor project add "C:\Users\Name\Projects" # add parent folder of Laravel projects
gacor run                                  # launch the stack
```

Optional extras:

```powershell
gacor database install   # MySQL, MariaDB, or PostgreSQL
gacor cache use          # Redis cache
gacor secure             # HTTPS for detected projects
```

Then check and manage everything with:

```powershell
gacor status   # see what's running
gacor stop     # stop all services
```

---

## ⚙️ How It Works

GACOR downloads and manages PHP, Nginx, and optional selected database servers; it does **not** install Laravel or manage project dependencies.

1. Select PHP and Nginx versions before running `gacor run`.
2. You can install multiple database engines/versions (for example MySQL and PostgreSQL) and switch the active one with `gacor database use`.
3. Only the **active database** is used by `gacor run`, and each database server can contain multiple databases.
4. `gacor run` follows the active **profile**:

| Profile | Services started by `gacor run` |
|---:|---|
| 1 | PHP and Nginx |
| 2 | PHP, Nginx, and database |
| 3 | PHP, Nginx, database, and Redis cache |

The default profile is 1, or 2/3 when a database/cache is present in `gacor.json`. Installing a database or cache for the first time prompts whether to switch the default profile.

### 📁 Laravel Project Discovery

Add a **parent directory** containing your Laravel projects with `gacor project add`.

- Discovery checks only the parent directory's **immediate child folders**.
- A project is identified by its `artisan` file.
- Discovery is **not recursive** and does not detect a Laravel project placed directly in the parent directory.
- Each detected project is served from its `public` folder at `<folder-name>.test`.

> [!WARNING]
> `gacor run` regenerates the selected Nginx version's `conf\nginx.conf`. Manual changes to that generated file can be overwritten the next time `gacor run` executes.

`gacor run` updates the Windows hosts file for detected `.test` domains and requests administrator access when required. GACOR-managed entries are marked in that file; removing or changing project folders does not necessarily remove old marked entries.

### 🌐 Ports & Binding

| Service | Default port | Binding |
|---|---:|---|
| PHP FastCGI | 9000 | `127.0.0.1` |
| Nginx HTTP | 80 | All interfaces unless restricted by Windows Firewall |
| Nginx HTTPS | 443 | All interfaces unless restricted by Windows Firewall |
| MySQL | 3306 | `127.0.0.1` |
| MariaDB | 3307 | `127.0.0.1` |
| PostgreSQL | 5432 | `127.0.0.1` |
| Redis | 6379 | `127.0.0.1` |

These ports must be available for the selected services.

> [!WARNING]
> The generated Nginx configuration does not explicitly bind HTTP/HTTPS to loopback, so do not assume the web server is inaccessible from other devices on the network. Use Windows Firewall and trusted networks accordingly.

---

## 🖥️ Access from Another Device (HOST)

Run your Laravel project per-project using `php artisan serve` — no need to touch `gacor run`.

### 1️⃣ Find your local IP

```cmd
ipconfig | findstr /i "IPv4"
```

### 2️⃣ Run Laravel

```bash
php artisan serve --host=0.0.0.0 --port=8000
```

Open from another device: `http://<your-IP>:8000`

> 🔥 Make sure Windows Firewall allows inbound TCP on that port (**Private** profile)

### 3️⃣ (Optional) Vite dev server

If your project uses Vite, add this to `vite.config.js`:

```js
server: {
  host: '0.0.0.0',
  port: 5173,
  strictPort: true,
  origin: 'http://<your-IP>:5173',
  hmr: { host: '<your-IP>' },
  cors: true,
}
```

Then run as usual:

```bash
npm run dev
```

---

### ⚠️ Quick Troubleshooting

| Issue | Fix |
|---|---|
| HMR not connecting | `hmr.host` must be your LAN IP, not `localhost` |
| Assets fail to load | Check `public/hot` → should contain your LAN IP, not `localhost` |
| CORS error | Make sure `cors: true` is set in the Vite config |
| Don't want to deal with HMR | Run `npm run build` → assets are served directly via `artisan serve`, no need to open port 5173 |

> [!NOTE]
> 💡 **Tip:** IP changes often? Use an environment variable instead of hardcoding it:
>
> ```js
> origin: 'http://' + process.env.LAN_IP + ':5173'
> ```

---

## 🗂️ Directory Structure

By default, GACOR stores its configuration and runtime files in `%USERPROFILE%\.gacor`. Set the `GACOR_HOME` environment variable to use a different directory.

```text
%USERPROFILE%\.gacor\
├── gacor.exe
├── gacor.json                 ← GACOR configuration
├── bin\
│   ├── mkcert.exe             ← downloaded when running `gacor secure`
│   ├── php\
│   │   └── <version>\         ← PHP runtime
│   ├── nginx\
│   │   └── <version>\         ← Nginx runtime and configuration
│   ├── database\
│   │   ├── mysql\<version>\       ← MySQL binaries
│   │   ├── mariadb\<version>\     ← MariaDB binaries
│   │   └── postgresql\<version>\  ← PostgreSQL binaries
│   └── cache\
│       └── redis\<version>\   ← Redis cache runtime
├── database\                  ← generated database server configuration
├── data\
│   └── database\
│       └── <engine>\<version>\ ← database server data
├── certs\                     ← project HTTPS certificates
├── php.pid
├── nginx.pid
└── database.pid               ← present while a database process is tracked
```

Runtime, data, and certificate directories are created as needed. Database data is stored separately from the database server binaries.

---

## 🎛️ Interactive Menu

Run `gacor` without arguments to open the interactive menu.

- **Arrow keys** — navigate
- **Enter** — select an item or open a submenu
- **Esc** — go back or exit
- **Search field** — find commands quickly

The menu includes PHP, Nginx, database, cache, projects, and environment actions — including the new Redis cache section.

---

## 🧰 Commands

### 🐘 PHP

```bash
gacor php install          # select a stable version to download
gacor php install 8.3.12   # download a specific stable version
gacor php use              # select and activate a PHP version
gacor php use-pre          # download and activate a PHP pre-release
gacor php check            # check installed versions and interactively update one version
gacor php remove           # select an installed PHP version and remove it
```

<details>
<summary>📝 PHP notes</summary>

- `gacor php remove` deletes the selected version's installation files. Removing the active version stops PHP, clears the `current` link and the active PHP fields in `gacor.json`; select a replacement with `gacor php use` afterwards.
- `gacor php use-pre` displays available pre-release builds from PHP QA (such as RC, dev, alpha, or beta), then downloads and activates the selected version. These builds are experimental and may be unstable.
- `install` only downloads stable releases. Use `use-pre` to install and activate a pre-release version.
- `check` updates at most one installed `major.minor` line per invocation and removes the superseded version after a successful update. Updating the active PHP version with `check` requires PHP to be stopped first.

</details>

### 🌐 Nginx

```bash
gacor nginx install        # select a version to download
gacor nginx install 1.26.3 # download a specific version
gacor nginx use            # select, download if needed, and activate an Nginx version
gacor nginx check          # check for and update to the latest version
gacor nginx remove         # select an installed Nginx version and remove it
```

`gacor nginx remove` deletes the selected version's installation directory. Removing the active version stops Nginx if necessary and clears `nginx_version` in `gacor.json`.

### 🗄️ Database

```bash
gacor database install      # select an engine and version, then initialize the server
gacor database use          # choose which installed database is active for gacor run
gacor database start        # start the active database server
gacor database status       # display active server status, host, port, and initial database
gacor database stop         # stop the active database server
gacor database show         # open a menu to view, create, or delete databases
gacor database show toko    # create a database named "toko"
gacor database remove       # remove an installed database engine and its data
```

> `gacor db` is an alias for `gacor database`.

<details>
<summary>📝 Database notes</summary>

- During installation, GACOR asks for an initial database name, username, and password.
- You can install multiple database engines (for example MySQL and PostgreSQL); each configured database keeps its own settings in `gacor.json` under `databases`, and `active_database` determines which one `gacor run` uses.
- Database servers bind only to `127.0.0.1`.
- Passwords are **not stored**, but GACOR records whether the server was configured with a password; database commands skip the administrator password prompt when no password was set. Save the password when prompted because it cannot be recovered later.
- The `show` command automatically starts the database server if it is not already running. Without a name, it opens a menu to list, create, or delete databases. With a name, it creates that database using the configured GACOR user.
- Database management through the interactive menu requires the database administrator password. Stopping MySQL or MariaDB may also prompt for it; PostgreSQL shutdown does not require that password.
- GACOR refuses to initialize or start a database if its configured port is already in use, rather than connecting to another server on that port.
- Initial database and user names must be at most 63 ASCII characters, begin with a letter or underscore, and contain only letters, digits, or underscores.
- `gacor database remove` selects the engine to remove when multiple databases are configured, stops it if it is the active running database, deletes its binaries, data, and generated configuration, and updates `gacor.json`.

</details>

### 🧠 Cache

```bash
gacor cache use      # select, download if needed, and activate a Redis version
gacor cache start    # start Redis
gacor cache status   # show Redis status
gacor cache stop     # stop Redis
gacor cache remove   # remove the installed Redis cache
```

`gacor cache remove` stops Redis if it is running, deletes the installed Redis files, and clears the cache fields in `gacor.json`.

### 📁 Laravel Projects

```bash
gacor project                                  # open the project menu
gacor project add "C:\Users\Name\Projects"     # add a parent directory
gacor project change                           # change the discovery directory
gacor project list                             # list detected projects
```

The project menu offers `add` if no discovery directory has been configured, and `change` once a directory has been added.

### ▶️ Running the Environment

```bash
gacor run          # start services selected by the active profile
gacor profile      # choose a run profile interactively
gacor profile show # display the active profile
gacor profile use 3 # set profile 1, 2, or 3 directly
gacor status       # display service status
gacor stop         # stop PHP, Nginx, and the selected database/cache
```

The configured profile is stored in `gacor.json`. If it is not set, GACOR infers profile 2 when a database is configured and profile 3 when Redis is configured; otherwise it uses profile 1. When a database or Redis cache is installed for the first time, GACOR asks whether to change the default profile to 2 or 3.

`gacor run` generates virtual host configurations for detected projects using the `<project-folder-name>.test` domain and serves each project's `public` directory.

### 🔐 HTTPS

```bash
gacor secure    # set up HTTPS certificates for detected projects
```

`gacor secure` installs mkcert's local root CA, creates certificates for detected projects, and regenerates Nginx configuration to redirect HTTP to HTTPS. After setup, run `gacor stop` followed by `gacor run` so Nginx uses the updated configuration. The root CA and certificates are local to this Windows development environment.

### ⚙️ Configuration

```bash
gacor config    # display the configuration summary
```

The configuration file is located at `%USERPROFILE%\.gacor\gacor.json` by default, or inside the directory specified by `GACOR_HOME`. It stores selected versions, the run profile, database/cache settings, project parent folders, and PHP defaults.

| PHP default | Value |
|---|---|
| FastCGI workers | 4 |
| Upload limit | 100M |
| Memory limit | 256M |
| Timezone | `Asia/Jakarta` |

GACOR creates `php.ini` from PHP's development template; it does not overwrite an existing `php.ini`.

> [!CAUTION]
> Database passwords are intentionally not saved. Back up `gacor.json`, the `data` directory, and any certificates you need before moving or removing `GACOR_HOME`.

---

## 🏆 Comparison

GACOR CLI is designed for developers who prefer managing their PHP development environment directly from the command line (CLI).

| Feature | GACOR CLI | Laragon | Laravel Herd | XAMPP |
|---|:---:|:---:|:---:|:---:|
| PHP version management | ✅ | ✅ | ✅ | Manual |
| Web server | Nginx | Apache / Nginx | Nginx | Apache |
| MariaDB | ✅ | ✅ | Herd Pro | ✅ |
| MySQL | ✅ | ✅ | Herd Pro | — |
| PostgreSQL | ✅ | ✅ | Herd Pro | — |
| Redis cache | ✅ | — | Herd Pro | — |

*Feature availability may vary depending on the edition, configuration, and installed components.*

---

## 🛠️ Credits & Third-Party Binaries

GACOR is an installer and process manager — it doesn't bundle or modify these binaries, just downloads them from their official sources or project releases:

| Tool | Source | License |
|---|---|---|
| PHP | [windows.php.net](https://windows.php.net/download/) | PHP License |
| Nginx | [nginx.org](https://nginx.org/en/download.html) | BSD 2-Clause |
| mkcert | [FiloSottile/mkcert](https://github.com/FiloSottile/mkcert) | BSD 3-Clause |
| MySQL | [mysql.com](https://www.mysql.com/) | GPLv2, by Oracle |
| MariaDB | [mariadb.org](https://mariadb.org/) | GPLv2, by MariaDB Foundation |
| PostgreSQL | [postgresql.org](https://www.postgresql.org/) | PostgreSQL License |
| Redis for Windows | [redis-windows/redis-windows](https://github.com/redis-windows/redis-windows) | Apache-2.0 |

GACOR itself only automates the download, configuration, and lifecycle management of these tools for local PHP development on Windows. Each third-party component remains subject to its own license.