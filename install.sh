#!/usr/bin/env bash
# Installs or upgrades Waystation on a Linux server with systemd. Run with --help for the options.

set -euo pipefail

REPO=mattmiranda55/waystation
APP_DIR=/opt/waystation
APP_USER=waystation
PORT=8000
PG_SOCKET_DIR=/var/run/postgresql

domain=
db=
database_url=
proxy=
tls_cert=
tls_key=
version=latest
from_file=
dry_run=
assume_yes=

interactive=
upgrade=
local_postgres=
install_caddy=
arch=
pkg=
apt_updated=
tmp=
have_release=

usage() {
	cat <<'EOF'
Install Waystation on this server, or upgrade the install in /opt/waystation.

Usage:
  curl -fsSL https://waystation.mattmiranda.dev/install.sh | sudo bash
  curl -fsSL https://waystation.mattmiranda.dev/install.sh | sudo bash -s -- [options]

Options:
  --domain NAME         Domain Waystation answers on, such as crm.example.com
  --db TYPE             postgres, mysql or sqlite (default: postgres)
  --database-url URL    Connection URL for an existing database. With --db postgres and
                        no URL, Postgres is installed on this server.
  --proxy TYPE          caddy, nginx, apache or none (default: caddy)
  --tls-cert PATH       Certificate for nginx or apache (default: /etc/ssl/DOMAIN/fullchain.pem)
  --tls-key PATH        Private key for nginx or apache (default: /etc/ssl/DOMAIN/privkey.pem)
  --version TAG         Release to install, such as v0.1.0 (default: latest)
  --from-file PATH      Install from a release tarball on disk instead of downloading one
  --dry-run             Print every step without changing anything. Doesn't need root.
  --yes                 Don't ask. Anything not passed as an option uses its default.
  -h, --help            Show this help

Running it again on a server that has Waystation upgrades it in place.
EOF
}

say() { printf '%s\n' "$*"; }
step() { printf '\n==> %s\n' "$*"; }
warn() { printf 'Warning: %s\n' "$*" >&2; }
die() {
	printf 'Error: %s\n' "$*" >&2
	exit 1
}
dry() { [ -n "$dry_run" ]; }

run() {
	if dry; then
		printf '    would run: %s\n' "$*"
		return
	fi
	"$@"
}

run_sh() {
	if dry; then
		printf '    would run: %s\n' "$1"
		return
	fi
	bash -c "$1"
}

app() {
	if dry; then
		printf '    would run as %s: %s/waystation %s\n' "$APP_USER" "$APP_DIR" "$*"
		return
	fi
	(cd "$APP_DIR" && runuser -u "$APP_USER" -- ./waystation "$@")
}

# Reads the file's content from stdin. Dry runs print it with database passwords masked.
write_file() {
	local path=$1 mode=$2 owner=$3 content
	content=$(cat)
	if dry; then
		printf '    would write %s (mode %s, owner %s):\n' "$path" "$mode" "$owner"
		printf '%s\n' "$content" | sed -e 's#://\([^:/@]*\):[^@]*@#://\1:****@#g' -e 's/^/        /'
		return
	fi
	install -m "$mode" -o "${owner%:*}" -g "${owner#*:}" /dev/null "$path"
	printf '%s\n' "$content" >"$path"
}

backup() {
	if [ -f "$1" ]; then
		run cp -p "$1" "$1.before-waystation"
	fi
}

has_tty() { { : </dev/tty; } 2>/dev/null; }

prompt() {
	local text=$1 default=${2-}
	read -r -p "$text${default:+ [$default]}: " REPLY </dev/tty
	REPLY=${REPLY:-$default}
}

version_ge() { [ "$(printf '%s\n' "$2" "$1" | sort -V | head -n1)" = "$2" ]; }

valid_domain() { [[ $1 =~ ^([A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?\.)+[A-Za-z]{2,63}$ ]]; }

valid_path() { [[ $1 =~ ^/[A-Za-z0-9._/-]+$ ]]; }

need_value() {
	[ $# -ge 2 ] || die "$1 needs a value."
	printf '%s' "$2"
}

parse_args() {
	while [ $# -gt 0 ]; do
		case $1 in
		--domain)
			domain=$(need_value "$@")
			shift 2
			;;
		--db)
			db=$(need_value "$@")
			shift 2
			;;
		--database-url)
			database_url=$(need_value "$@")
			shift 2
			;;
		--proxy)
			proxy=$(need_value "$@")
			shift 2
			;;
		--tls-cert)
			tls_cert=$(need_value "$@")
			shift 2
			;;
		--tls-key)
			tls_key=$(need_value "$@")
			shift 2
			;;
		--version)
			version=$(need_value "$@")
			shift 2
			;;
		--from-file)
			from_file=$(need_value "$@")
			shift 2
			;;
		--dry-run)
			dry_run=1
			shift
			;;
		--yes | -y)
			assume_yes=1
			shift
			;;
		-h | --help)
			usage
			exit 0
			;;
		*) die "Unknown option $1. Run with --help to see the options." ;;
		esac
	done

	case $db in "" | postgres | mysql | sqlite) ;; *) die "--db must be postgres, mysql or sqlite." ;; esac
	case $proxy in "" | caddy | nginx | apache | none) ;; *) die "--proxy must be caddy, nginx, apache or none." ;; esac
	if [ -n "$from_file" ] && [ ! -f "$from_file" ]; then
		die "$from_file doesn't exist."
	fi
	if [ -z "$assume_yes" ] && has_tty; then
		interactive=1
	fi
}

preflight() {
	step "Checking this server"

	[ "$(uname -s)" = Linux ] || die "Waystation installs on Linux. This server runs $(uname -s)."
	case $(uname -m) in
	x86_64 | amd64) arch=amd64 ;;
	aarch64 | arm64) arch=arm64 ;;
	*) die "There's no Waystation build for $(uname -m). Releases cover x86_64 and arm64." ;;
	esac
	[ -d /run/systemd/system ] || die "systemd isn't running. The installer sets Waystation up as systemd services."

	if command -v apt-get >/dev/null; then
		pkg=apt
	elif command -v dnf >/dev/null; then
		pkg=dnf
	else
		die "This server has neither apt nor dnf. The installer supports Debian, Ubuntu, and RHEL and its relatives."
	fi

	local tool
	for tool in curl tar sha256sum runuser install sort; do
		command -v "$tool" >/dev/null || die "$tool isn't installed. Install it and run the installer again."
	done

	if ! dry && [ "$(id -u)" -ne 0 ]; then
		die "Run the installer as root, for example: curl -fsSL https://waystation.mattmiranda.dev/install.sh | sudo bash"
	fi

	local os
	# shellcheck source=/dev/null
	os=$(. /etc/os-release 2>/dev/null && printf '%s' "${PRETTY_NAME:-}")
	say "    ${os:-Linux}, $arch, $pkg"

	if [ -f "$APP_DIR/.env" ]; then
		upgrade=1
		say "    Found an install in $APP_DIR"
	fi
}

gather() {
	if [ -z "$domain" ]; then
		[ -n "$interactive" ] || die "Pass --domain. There's no terminal to ask on."
		while :; do
			prompt "Domain for Waystation, such as crm.example.com"
			valid_domain "$REPLY" && break
			say "That isn't a domain name. Enter one like crm.example.com."
		done
		domain=$REPLY
	fi
	valid_domain "$domain" || die "$domain isn't a domain name."

	if [ -n "$database_url" ] && [ -z "$db" ]; then
		case $database_url in
		postgres://*) db=postgres ;;
		mysql://* | mariadb://*) db=mysql ;;
		sqlite:*) db=sqlite ;;
		*) die "The database URL has to start with postgres://, mysql:// or mariadb://." ;;
		esac
	fi

	if [ -z "$db" ]; then
		if [ -n "$interactive" ]; then
			while :; do
				prompt "Database: postgres, mysql or sqlite" postgres
				case $REPLY in postgres | mysql | sqlite) break ;; esac
				say "Enter postgres, mysql or sqlite."
			done
			db=$REPLY
		else
			db=postgres
		fi
	fi

	case $db in
	postgres)
		if [ -z "$database_url" ] && [ -n "$interactive" ]; then
			prompt "Postgres URL, or leave empty to install Postgres on this server"
			database_url=$REPLY
		fi
		if [ -z "$database_url" ]; then
			local_postgres=1
			database_url="postgres://$APP_USER@/$APP_USER?host=$PG_SOCKET_DIR"
		fi
		;;
	mysql)
		if [ -z "$database_url" ]; then
			[ -n "$interactive" ] || die "Pass --database-url for MySQL. The installer doesn't install MySQL."
			while [ -z "$database_url" ]; do
				prompt "MySQL URL, such as mysql://waystation:password@db.internal/waystation"
				database_url=$REPLY
			done
		fi
		;;
	sqlite)
		[ -z "$database_url" ] || die "--database-url isn't used with SQLite. The database goes in $APP_DIR/storage."
		database_url="sqlite://$APP_DIR/storage/database.sqlite"
		;;
	esac

	if [ -z "$local_postgres" ] && [ "$db" != sqlite ]; then
		case $db:$database_url in
		postgres:postgres://* | mysql:mysql://* | mysql:mariadb://*) ;;
		postgres:*) die "A Postgres URL has to start with postgres://." ;;
		mysql:*) die "A MySQL URL has to start with mysql://, or mariadb:// for MariaDB." ;;
		esac
	fi
	local unsafe='[[:space:]"#'"'"']'
	if [[ $database_url =~ $unsafe ]]; then
		die "The database URL has a space, quote or #. Percent-encode those characters, as in %23 for #."
	fi

	if [ -z "$proxy" ]; then
		if [ -n "$interactive" ]; then
			while :; do
				prompt "Proxy for TLS: caddy, nginx, apache or none" caddy
				case $REPLY in caddy | nginx | apache | none) break ;; esac
				say "Enter caddy, nginx, apache or none."
			done
			proxy=$REPLY
		else
			proxy=caddy
		fi
	fi

	if [ "$proxy" = nginx ] || [ "$proxy" = apache ]; then
		if [ -z "$tls_cert" ] && [ -n "$interactive" ]; then
			prompt "Certificate file" "/etc/ssl/$domain/fullchain.pem"
			tls_cert=$REPLY
		fi
		if [ -z "$tls_key" ] && [ -n "$interactive" ]; then
			prompt "Private key file" "/etc/ssl/$domain/privkey.pem"
			tls_key=$REPLY
		fi
		tls_cert=${tls_cert:-/etc/ssl/$domain/fullchain.pem}
		tls_key=${tls_key:-/etc/ssl/$domain/privkey.pem}
		valid_path "$tls_cert" || die "$tls_cert has to be an absolute path of letters, numbers, dots, dashes and slashes."
		valid_path "$tls_key" || die "$tls_key has to be an absolute path of letters, numbers, dots, dashes and slashes."
	fi
}

check_install() {
	step "Checking what the install needs"

	if command -v ss >/dev/null && [ -n "$(ss -ltnH "sport = :$PORT")" ]; then
		die "Something is already listening on port $PORT. Waystation needs it."
	fi

	local addresses
	addresses=$(getent ahosts "$domain" 2>/dev/null | awk '{print $1}' | sort -u | tr '\n' ' ') || true
	if [ -n "$addresses" ]; then
		say "    $domain resolves to $addresses"
	elif [ "$proxy" = caddy ]; then
		warn "$domain doesn't resolve yet. Caddy can't get a certificate until it points at this server."
	else
		warn "$domain doesn't resolve yet."
	fi

	if [ -n "$local_postgres" ]; then
		if command -v psql >/dev/null && id postgres >/dev/null 2>&1; then
			check_postgres_version
			say "    Postgres is installed. The installer adds a $APP_USER role and database to it."
		else
			say "    Postgres isn't installed. The installer adds it from the $pkg repositories."
		fi
	fi

	case $proxy in
	caddy)
		if command -v caddy >/dev/null; then
			local v
			v=$(caddy version | awk '{print $1}')
			v=${v#v}
			version_ge "$v" 2.10 || die "Caddy $v is installed. Waystation needs 2.10 or later for ML-KEM. Upgrade Caddy and run the installer again."
			say "    Caddy $v is installed. The installer adds a site for $domain to it."
		else
			install_caddy=1
			say "    Caddy isn't installed. The installer adds it from Caddy's package repository."
		fi
		;;
	nginx | apache)
		if [ "$proxy" = nginx ]; then
			command -v nginx >/dev/null || die "Nginx isn't installed. Install it first, or use --proxy caddy."
		else
			command -v apache2ctl >/dev/null || command -v apachectl >/dev/null || die "Apache isn't installed. Install it first, or use --proxy caddy."
		fi
		command -v openssl >/dev/null || die "openssl isn't installed, so the installer can't check its version."
		local ssl
		ssl=$(openssl version | awk '{print $2}')
		version_ge "$ssl" 3.5 || die "This server has OpenSSL $ssl. ML-KEM in $proxy needs OpenSSL 3.5 or later. Use --proxy caddy instead, which brings its own TLS."
		[ -e "$tls_cert" ] || die "There's no certificate at $tls_cert. Put it there first, or use --proxy caddy, which gets its own."
		[ -e "$tls_key" ] || die "There's no private key at $tls_key. Put it there first, or use --proxy caddy, which gets its own."
		say "    OpenSSL $ssl, certificate at $tls_cert"
		;;
	none)
		say "    No proxy. Point your own proxy at 127.0.0.1:$PORT."
		;;
	esac
}

check_postgres_version() {
	local v
	v=$(psql --version | awk '{print $3}')
	version_ge "$v" 14 || die "Postgres $v is installed. Waystation needs 14 or later."
}

summary() {
	local database proxy_line
	case $db in
	postgres) database=Postgres ;;
	mysql) database=MySQL ;;
	sqlite) database="SQLite in $APP_DIR/storage" ;;
	esac
	if [ -n "$local_postgres" ]; then
		database="Postgres on this server"
	elif [ "$db" != sqlite ]; then
		database="$database at $(printf '%s' "$database_url" | sed 's#://\([^:/@]*\):[^@]*@#://\1:****@#')"
	fi
	case $proxy in
	caddy) proxy_line="Caddy" ;;
	nginx) proxy_line="Nginx, with $tls_cert" ;;
	apache) proxy_line="Apache, with $tls_cert" ;;
	none) proxy_line="None. Waystation listens on 127.0.0.1:$PORT." ;;
	esac

	step "Waystation will be installed with these settings"
	say "    Domain     $domain"
	say "    Database   $database"
	say "    Proxy      $proxy_line"
	say "    Version    $version"
	say "    Directory  $APP_DIR"
}

confirm() {
	dry && return
	[ -n "$assume_yes" ] && return
	[ -n "$interactive" ] || die "There's no terminal to confirm on. Pass --yes to install without prompts."
	prompt "Install Waystation? (y/n)" n
	case $REPLY in y | Y | yes) ;; *) die "Stopped. Nothing was installed." ;; esac
}

fetch_release() {
	step "Downloading Waystation"

	tmp=$(mktemp -d)
	trap 'rm -rf "$tmp"' EXIT
	local asset="waystation-linux-$arch.tar.gz" base

	if [ -n "$from_file" ]; then
		cp "$from_file" "$tmp/$asset"
		say "    Using $from_file. It isn't checked against a release checksum."
	else
		if [ "$version" = latest ]; then
			base="https://github.com/$REPO/releases/latest/download"
		else
			base="https://github.com/$REPO/releases/download/$version"
		fi
		if ! curl -fsSL -o "$tmp/$asset" "$base/$asset" || ! curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt"; then
			if dry; then
				warn "Couldn't download $base/$asset. A real run stops here. To test with a tarball you built, pass --from-file."
				return
			fi
			die "Couldn't download $base/$asset."
		fi
		if ! (cd "$tmp" && grep -E "[ *]$asset\$" checksums.txt | sha256sum --check --status); then
			die "$asset doesn't match the release's checksums.txt. Nothing was installed."
		fi
		say "    $asset matches checksums.txt"
	fi

	mkdir "$tmp/release"
	tar -xzf "$tmp/$asset" -C "$tmp/release"
	[ -x "$tmp/release/waystation" ] || die "The tarball has no waystation binary at its root."
	[ -d "$tmp/release/public/build" ] || die "The tarball has no public/build directory."
	[ -d "$tmp/release/deploy" ] || die "The tarball has no deploy directory."
	have_release=1
}

pkg_install() {
	if [ "$pkg" = apt ]; then
		if [ -z "$apt_updated" ]; then
			run apt-get update
			apt_updated=1
		fi
		run env DEBIAN_FRONTEND=noninteractive apt-get install -y "$@"
	else
		run dnf install -y "$@"
	fi
}

setup_postgres() {
	step "Setting up Postgres"

	if ! command -v psql >/dev/null || ! id postgres >/dev/null 2>&1; then
		if [ "$pkg" = apt ]; then
			pkg_install postgresql
		else
			if dnf -q module list postgresql >/dev/null 2>&1; then
				run dnf -y module enable postgresql:16
			fi
			pkg_install postgresql-server
			if [ ! -f /var/lib/pgsql/data/PG_VERSION ]; then
				run postgresql-setup --initdb
			fi
		fi
		run systemctl enable --now postgresql
		dry || check_postgres_version
	fi

	if dry; then
		say "    would create the $APP_USER role and database if they don't exist"
		return
	fi
	if [ "$(pg_query "SELECT 1 FROM pg_roles WHERE rolname = '$APP_USER'")" != 1 ]; then
		pg_query "CREATE ROLE $APP_USER LOGIN" >/dev/null
	fi
	if [ "$(pg_query "SELECT 1 FROM pg_database WHERE datname = '$APP_USER'")" != 1 ]; then
		(cd / && runuser -u postgres -- createdb -O "$APP_USER" "$APP_USER")
	fi
	say "    $APP_USER connects over $PG_SOCKET_DIR with peer authentication, so there's no password"
}

pg_query() { (cd / && runuser -u postgres -- psql -v ON_ERROR_STOP=1 -tAc "$1"); }

setup_caddy() {
	step "Installing Caddy"

	if [ "$pkg" = apt ]; then
		pkg_install gnupg ca-certificates
		run_sh "curl -1sLf https://dl.cloudsmith.io/public/caddy/stable/gpg.key | gpg --dearmor --yes -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg"
		run_sh "curl -1sLf https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt > /etc/apt/sources.list.d/caddy-stable.list"
		apt_updated=
		pkg_install caddy
	else
		pkg_install 'dnf-command(copr)'
		run dnf copr enable -y @caddy/caddy
		pkg_install caddy
	fi
	run systemctl enable --now caddy
}

place_files() {
	step "Installing files in $APP_DIR"

	if ! id "$APP_USER" >/dev/null 2>&1; then
		run useradd --system --user-group --home-dir "$APP_DIR" --no-create-home --shell /usr/sbin/nologin "$APP_USER"
	fi
	run install -d -m 0755 -o root -g root "$APP_DIR"
	local dir
	for dir in storage storage/app storage/app/private storage/app/public storage/framework storage/framework/sessions storage/logs; do
		run install -d -m 0750 -o "$APP_USER" -g "$APP_USER" "$APP_DIR/$dir"
	done

	if dry; then
		say "    would copy waystation, public/ and deploy/ from the tarball into $APP_DIR"
		return
	fi
	install -m 0755 -o root -g root "$tmp/release/waystation" "$APP_DIR/waystation.new"
	mv -f "$APP_DIR/waystation.new" "$APP_DIR/waystation"
	for dir in public deploy; do
		rm -rf "${APP_DIR:?}/$dir.new" "${APP_DIR:?}/$dir.old"
		cp -R "$tmp/release/$dir" "$APP_DIR/$dir.new"
		chown -R root:root "$APP_DIR/$dir.new"
		if [ -d "$APP_DIR/$dir" ]; then
			mv "$APP_DIR/$dir" "$APP_DIR/$dir.old"
		fi
		mv "$APP_DIR/$dir.new" "$APP_DIR/$dir"
		rm -rf "${APP_DIR:?}/$dir.old"
	done
}

write_env() {
	step "Writing $APP_DIR/.env"

	local key
	if dry; then
		key='<generated by waystation key:generate --show>'
	else
		key=$(cd "$APP_DIR" && runuser -u "$APP_USER" -- env APP_CIPHER=AES-256-GCM ./waystation key:generate --show | grep -o 'base64:[A-Za-z0-9+/=]*' | head -n1) || key=
		[ -n "$key" ] || die "waystation key:generate --show didn't print a key."
	fi

	write_file "$APP_DIR/.env" 0640 "root:$APP_USER" <<EOF
APP_NAME=Waystation
APP_ENV=production
APP_KEY=$key
APP_CIPHER=AES-256-GCM
APP_DEBUG=false
APP_URL=https://$domain

PASSWORD_SIGN_IN=true

LOG_CHANNEL=stderr
LOG_LEVEL=info

DATABASE_URL=$database_url

SESSION_DRIVER=database
CACHE_STORE=database
QUEUE_CONNECTION=database
EOF
}

write_units() {
	step "Setting up systemd services"

	local after=network-online.target
	if [ -n "$local_postgres" ]; then
		after="$after postgresql.service"
	fi

	unit_service waystation "Waystation web server" "$APP_DIR/waystation" "$after" |
		write_file /etc/systemd/system/waystation.service 0644 root:root
	unit_service waystation-queue "Waystation queue worker" "$APP_DIR/waystation queue:work" "$after" |
		write_file /etc/systemd/system/waystation-queue.service 0644 root:root

	write_file /etc/systemd/system/waystation-schedule.service 0644 root:root <<EOF
[Unit]
Description=Waystation scheduled tasks
After=$after

[Service]
Type=oneshot
User=$APP_USER
Group=$APP_USER
WorkingDirectory=$APP_DIR
ExecStart=$APP_DIR/waystation schedule:run
NoNewPrivileges=true
ProtectSystem=full
ProtectHome=true
PrivateTmp=true
EOF

	write_file /etc/systemd/system/waystation-schedule.timer 0644 root:root <<EOF
[Unit]
Description=Run Waystation scheduled tasks every minute

[Timer]
OnCalendar=*-*-* *:*:00
AccuracySec=1s

[Install]
WantedBy=timers.target
EOF

	run systemctl daemon-reload
	run systemctl enable --now waystation.service waystation-queue.service waystation-schedule.timer
}

unit_service() {
	cat <<EOF
[Unit]
Description=$2
After=$4
Wants=network-online.target

[Service]
User=$APP_USER
Group=$APP_USER
WorkingDirectory=$APP_DIR
ExecStart=$3
Restart=always
RestartSec=5
NoNewPrivileges=true
ProtectSystem=full
ProtectHome=true
PrivateTmp=true

[Install]
WantedBy=multi-user.target
EOF
}

render() {
	sed -e "s#/etc/ssl/crm\.example\.com/fullchain\.pem#$tls_cert#g" \
		-e "s#/etc/ssl/crm\.example\.com/privkey\.pem#$tls_key#g" \
		-e "s#crm\.example\.com#$domain#g" \
		"$tmp/release/deploy/$1"
}

configure_proxy() {
	[ "$proxy" = none ] && return
	step "Configuring $proxy for $domain"

	if [ -z "$have_release" ]; then
		say "    would write deploy/$(sample_name) from the tarball with $domain filled in"
		return
	fi

	case $proxy in
	caddy) configure_caddy ;;
	nginx) configure_nginx ;;
	apache) configure_apache ;;
	esac
}

sample_name() {
	case $proxy in
	caddy) printf Caddyfile ;;
	nginx) printf nginx.conf ;;
	apache) printf apache.conf ;;
	esac
}

configure_caddy() {
	if [ -n "$install_caddy" ]; then
		backup /etc/caddy/Caddyfile
		render Caddyfile | write_file /etc/caddy/Caddyfile 0644 root:root
	else
		render Caddyfile | write_file /etc/caddy/waystation.caddy 0644 root:root
		if ! grep -qx 'import waystation.caddy' /etc/caddy/Caddyfile 2>/dev/null; then
			backup /etc/caddy/Caddyfile
			run_sh "printf '\nimport waystation.caddy\n' >> /etc/caddy/Caddyfile"
		fi
	fi

	if ! run caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile; then
		if [ -f /etc/caddy/Caddyfile.before-waystation ]; then
			cp -p /etc/caddy/Caddyfile.before-waystation /etc/caddy/Caddyfile
		fi
		rm -f /etc/caddy/waystation.caddy
		die "Caddy rejected the config, so the installer put the old one back. Waystation is running on 127.0.0.1:$PORT."
	fi
	run systemctl reload caddy
}

configure_nginx() {
	allow_selinux_proxy
	render nginx.conf | write_file /etc/nginx/conf.d/waystation.conf 0644 root:root
	if ! run nginx -t; then
		rm -f /etc/nginx/conf.d/waystation.conf
		die "Nginx rejected the config, so the installer removed it. Waystation is running on 127.0.0.1:$PORT."
	fi
	run systemctl reload nginx
}

configure_apache() {
	allow_selinux_proxy
	if command -v a2ensite >/dev/null; then
		render apache.conf | write_file /etc/apache2/sites-available/waystation.conf 0644 root:root
		run a2enmod ssl http2 proxy proxy_http headers
		run a2ensite waystation
		if ! run apache2ctl configtest; then
			a2dissite waystation >/dev/null
			rm -f /etc/apache2/sites-available/waystation.conf
			die "Apache rejected the config, so the installer removed it. Waystation is running on 127.0.0.1:$PORT."
		fi
		run systemctl reload apache2
	else
		render apache.conf | write_file /etc/httpd/conf.d/waystation.conf 0644 root:root
		if ! run apachectl configtest; then
			rm -f /etc/httpd/conf.d/waystation.conf
			die "Apache rejected the config, so the installer removed it. Waystation is running on 127.0.0.1:$PORT."
		fi
		run systemctl reload httpd
	fi
}

# SELinux blocks Nginx and Apache from connecting to Waystation's port unless this is on.
allow_selinux_proxy() {
	if command -v getenforce >/dev/null && [ "$(getenforce)" = Enforcing ]; then
		run setsebool -P httpd_can_network_connect 1
	fi
}

wait_until_up() {
	if dry; then
		say "    would wait for http://127.0.0.1:$PORT/up to answer"
		return
	fi
	local _
	for _ in $(seq 30); do
		if curl -fsS -o /dev/null "http://127.0.0.1:$PORT/up" 2>/dev/null; then
			return
		fi
		sleep 1
	done
	die "Waystation didn't answer on port $PORT within 30 seconds. Check the log with: journalctl -u waystation"
}

# The setup page logs a one-time code the first time it's opened, so open it locally and read the log.
setup_code() {
	local since code
	since=$(date '+%Y-%m-%d %H:%M:%S')
	curl -sS -o /dev/null -H "Host: $domain" -H 'X-Forwarded-Proto: https' "http://127.0.0.1:$PORT/setup" || true
	sleep 1
	code=$(journalctl -u waystation --since "$since" -o cat | grep -o 'setup_code=[A-Z0-9-]*' | tail -n1 | cut -d= -f2) || code=
	printf '%s' "$code"
}

finish_install() {
	if dry; then
		step "Dry run finished. Nothing on this server changed."
		return
	fi

	local code
	code=$(setup_code)
	step "Waystation is running"
	if [ -n "$code" ]; then
		say "    Open https://$domain/setup and enter this setup code: $code"
	else
		warn "The setup code didn't show up in the log. Open https://$domain/setup, then run: journalctl -u waystation | grep setup_code"
	fi
	say "    Settings: $APP_DIR/.env. Add your SES settings there, then run: systemctl restart waystation waystation-queue"
	say "    Logs:     journalctl -u waystation -u waystation-queue -f"
	if [ "$proxy" = none ]; then
		say "    Point your proxy at 127.0.0.1:$PORT."
	else
		say "    If a firewall is on, open ports 80 and 443."
	fi
}

upgrade_install() {
	say "    Upgrading it. Setup options and prompts are skipped."
	fetch_release
	place_files
	step "Migrating the database"
	app migrate --force
	step "Restarting Waystation"
	run systemctl restart waystation.service waystation-queue.service
	wait_until_up
	if dry; then
		step "Dry run finished. Nothing on this server changed."
	else
		step "Waystation is upgraded"
	fi
}

main() {
	parse_args "$@"
	if dry; then
		say "Dry run: this prints each step and changes nothing."
	fi
	preflight

	if [ -n "$upgrade" ]; then
		upgrade_install
		return
	fi

	gather
	check_install
	summary
	confirm
	fetch_release
	if [ -n "$local_postgres" ]; then
		setup_postgres
	fi
	if [ -n "$install_caddy" ]; then
		setup_caddy
	fi
	place_files
	write_env
	step "Migrating the database"
	app migrate --force
	write_units
	configure_proxy
	wait_until_up
	finish_install
}

main "$@"
