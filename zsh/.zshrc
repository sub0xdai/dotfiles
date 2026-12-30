# z s h r c 

skip_global_compinit=1
export PATH="$HOME/.local/share/mise/shims:$PATH"
fpath=(
  $HOME/.zsh/completions
  $HOME/.local/share/mise/completions
  $fpath
)

export EZA_COLORS="\
reset:\
di=38;2;212;212;212:\
fi=38;2;176;176;176:\
ex=38;2;255;255;255:\
ln=38;2;80;88;93:\
lp=38;2;80;88;93:\
or=38;2;255;118;118:\
ur=38;5;108:\
uw=38;5;180:\
ux=38;5;174:\
ue=38;5;174:\
gr=38;5;108:\
gw=38;5;180:\
gx=38;5;174:\
tr=38;5;108:\
tw=38;5;180:\
tx=38;5;174:\
xx=38;2;71;71;71:\
hd=4;38;2;119;119;119:\
da=38;2;217;186;115:\
uu=38;2;119;119;119:\
gu=38;2;119;119;119:\
sn=38;2;176;176;176:\
sb=38;2;119;119;119:\
ga=38;2;134;205;130:\
gm=38;2;217;186;115:\
gd=38;2;255;118;118:\
gi=38;2;80;88;93:\
gc=38;2;255;118;118"




# Common aliases
alias cls="clear"
alias ls='eza --icons --group-directories-first --color=always'
alias ll='eza -lah --icons --group-directories-first --color=always'
alias la='eza -a --icons --group-directories-first --color=always'
alias l='eza -F --icons --group-directories-first --color=always'
alias l.='eza -a | grep -E "^\." --color=always' # Show only dot files
alias vim='nvim'
alias vi='nvim'
alias nano='nvim'
alias alert='/home/m0xu/dotfiles/scripts/alert.sh'
alias fetch='fastfetch'
alias shutdown='sync; shutdown -h now'
alias tor='cd ~/Documents/tor-browser && ./start-tor-browser.desktop'
alias commit='git add -A; git commit -m'
ssha() { [ -n "$SSH_AUTH_SOCK" ] || eval "$(ssh-agent -s)"; ssh-add "$@"; }
alias virt='virt-manager'
alias weather='curl wttr.in/melbourne'
alias fman='print -rl -- ${(ko)commands} | fzf | xargs man'
alias goproj='~/dotfiles/scripts/setup_go.sh'
alias installed='~/dotfiles/scripts/installed.sh'
alias i3-msg='i3-msg -s "$(ls -t /run/user/$(id -u)/i3/ipc-socket.* 2>/dev/null | head -1)"'
alias sysinfo='~/dotfiles/scripts/my_system.sh'
alias lg='lazygit'
alias gs='git status --short'
gd() { git diff "$@" ':!*lock'; }
alias hl='rg --passthru'
alias suod='sudo'
alias gerp='grep'
alias chomd='chmod'
command -v xdg-open &>/dev/null && alias open='xdg-open'
alias wiki="wikiman"
alias burpsuite="$HOME/dotfiles/scripts/run-burpsuite.sh"
alias wireshark="$HOME/dotfiles/scripts/run-wireshark.sh"
alias pentest='firefox -P pentest'
alias trust-ca="$HOME/dotfiles/scripts/trust-ca.sh"
alias C='claude --dangerously-skip-permissions'
alias cog-sse='docker run -d -e TRANSPORT_MODE=sse --env-file $HOME/cognee-mcp/.env -p 8000:8000 -v cognee_data:/app/.venv/lib/python3.12/site-packages/cognee/.cognee_system cognee/cognee-mcp:main' # @waiver TB-09: alias body is a single-quoted string
alias reset='setxkbmap -layout us' # Reset i3 after this
alias activate='source .venv/bin/activate'
alias yz='yazi' 
alias note='vim ~/1-projects/vaults/sub0x_vault/scratchpad.md'
alias cc-clean='pkill -f "claude" && echo "cleaned"'
alias cp='cp -i'
alias mv='mv -i'
alias mkdir='mkdir -p'
alias rm=' rm -I --preserve-root'
alias yayf="yay -Slq | fzf --multi --preview 'yay -Sii {1}' --preview-window=down:75% \
  | xargs -ro yay -S"
alias sio="sioyek"
alias limusic='limusic-app'
alias v="nvim"
alias agy="agy --dangerously-skip-permissions"

# Initialize a new project with your 'Ascended' AI configuration
alias c-init='cp -rn ~/.claude_template/* . && echo "🚀 Minimalist AI context initialized."'

# System maintenance aliases with path expansion
alias sysmaint='$HOME/dotfiles/scripts/sysmaintenance.sh'
alias sm='sysmaint'
alias sysm='sysmaint'  # Alternative short form

alias kebab='$HOME/dotfiles/scripts/kebab_case.sh'

yay() { PATH=/usr/bin:$PATH command yay "$@"; }
makepkg() { PATH=/usr/bin:$PATH command makepkg "$@"; }

# Function to find the project root and copy project_index.md
cpi() {
    # Find the root of the git repository
    local root_dir=$(git rev-parse --show-toplevel)

    # Check if a root directory was found
    if [ -z "$root_dir" ]; then
        echo "Error: Not a git repository. Cannot find project root."
        return 1
    fi

    local index_file="$root_dir/project_index.md"

    # Check if the index file exists
    if [ ! -f "$index_file" ]; then
        echo "Error: project_index.md not found in project root ($root_dir)."
        return 1
    fi

    # Copy the file's content to the clipboard
    copyq copy - < "$index_file"
    echo "✅ project_index.md copied to clipboard."
}


# field [n] [sep] - column n of stdin, split on sep (default: space runs); n=0 prints the line

field () 
{
  awk -F "${2:- }" "{ print \$${1:-1} }"
}

#  Open tar or zip
peel() {
  if [ -z "$1" ]; then
    echo "Usage: peel <archive>" >&2
    return 1
  fi

  if [ ! -f "$1" ]; then
    echo "peel: '$1' not found" >&2
    return 1
  fi

  if [[ "$1" == *.zip ]]; then
    unzip "$1"
  else
    tar xf "$1"
  fi
}

# Open the current path or file in GitHub
gho() {
	local file=$1
	local remote=${2:-origin}

	# get the git root dir, branch, and remote URL
	local gr=$(git rev-parse --show-toplevel)
	local branch=$(git rev-parse --abbrev-ref HEAD)
	local url=$(git config --get "remote.$remote.url")

	[[ -n $gr && -n $branch && -n $url ]] || return 1

	# construct the path
	local relpath=${PWD/#$gr/}
	[[ -n $file ]] && relpath+=/$file

	local rest user repo
	case $url in
		*://*) rest=${url#*://}; rest=${rest#*/} ;;
		*:*)   rest=${url#*:} ;;
		*)     return 1 ;;
	esac
	user=${rest%%/*}
	repo=${rest#*/}
	repo=${repo%.git}

	url="https://github.com/$user/$repo/tree/$branch$relpath"
	echo "$url"
	xdg-open "$url"
}

# New typst doc — scaffolds a math note using the @local stoic AMOLED template
# Usage: typnote [filename]  (defaults to main.typ)
# Theme lives at ~/.cache/typst/packages/local/stoic/1.0.0/
typnote() {
  local filename="${1:-main.typ}"
  [[ "$filename" != *.typ ]] && filename="${filename}.typ"

  if [[ ! -f "$filename" ]]; then
    cat > "$filename" << 'EOF'
#import "@local/stoic:1.0.0": stoic-doc
#show: stoic-doc

=
EOF
  fi
  nvim "$filename"
}
# Git remote set functions
git_sub0x() {
    REPO=${1:-$(basename $(pwd))}
    git remote set-url origin git@github-sub0xdai:sub0xdai/$REPO.git
}

gmb() {
    local main
    main=$(git symbolic-ref --short refs/remotes/origin/HEAD 2>/dev/null) || return 1
    main=${main#origin/}
    [[ -n $main ]] || return 1
    echo "$main"
}

migrate_repo() {
    echo "Target (1: sub0xdai-git, 2: tehuti-git):"
    read choice
    
    target_dir="$HOME/1-projects/"
    target_user=""
    target_email=""
    
    if [ "$choice" = "1" ]; then
        target_dir+="sub0xdai-git"
        target_user="sub0xdai"
        target_email="$SUB0X_EMAIL"
    else
        target_dir+="tehuti-git"
        target_user="tehuticode"
        target_email="$TEHUTI_EMAIL"
    fi

    mv "$1" "$target_dir/"
    cd "$target_dir/$1"
    git config --local user.name "$target_user"
    git config --local user.email "$target_email"
}

# Dir colors for traditional ls
if command -v dircolors &> /dev/null; then
    if [ -r ~/.dircolors ]; then
        eval "$(dircolors -b ~/.dircolors)"
    else
        eval "$(dircolors -b)"
    fi
else
    # Fallback color configuration matching Kanso Zen theme
    export LS_COLORS='di=38;5;109:ln=38;5;103:so=38;5;145:pi=38;5;145:ex=38;5;174:bd=38;5;109:cd=38;5;109:su=38;5;145:sg=38;5;145:tw=38;5;180:ow=38;5;109' # @waiver TB-09: one colon-separated string
fi

# Tmux aliases (session connect/attach/switch handled by sesh)
alias trs='tmux rename-session -t'
alias tls='tmux list-sessions'
alias tks='tmux kill-session -t'
alias tsave='tmux run-shell ~/.tmux/plugins/tmux-resurrect/scripts/save.sh'
alias trestore='tmux run-shell ~/.tmux/plugins/tmux-resurrect/scripts/restore.sh'
alias tsd='tsave && tmux detach'
alias tds='tmux detach'
tm() {
    if [ "$#" -gt 0 ]; then
        tmux "$@"
    else
        tmux attach || tmux new-session
    fi
}
alias tmn='tmux new-session'

# todo.txt via tuxedo (https://github.com/webstonehq/tuxedo)
# `t` is the sesh picker below, so the TUI is `td`.
export TODO_DIR="$HOME/todo" # @waiver TB-10: TODO_DIR is a tuxedo variable name
export TODO_FILE="$TODO_DIR/todo.txt" # @waiver TB-10: tuxedo variable
export DONE_FILE="$TODO_DIR/done.txt" # @waiver TB-10: tuxedo variable
alias td='tuxedo'        # TUI
alias tl='tuxedo ls'     # list (tl @work, tl +proj)
alias ta='tuxedo add'    # add (ta "call dentist tomorrow")

# Session picker — sesh + fzf entry point (works outside tmux)
# Tokyo Night palette
t() {
  sesh connect "$(
    sesh list -i | fzf \
      --ansi --no-sort --no-multi \
      --prompt '  ' \
      --pointer '▌' \
      --color 'fg:#a9b1d6,bg:-1,hl:#7aa2f7,fg+:#c0caf5,bg+:#292e42,hl+:#7dcfff' \
      --color 'info:#e0af68,prompt:#bb9af7,pointer:#7dcfff,marker:#9ece6a,spinner:#bb9af7' \
      --color 'border:#414868,label:#c0caf5,header:#7aa2f7' \
      --layout reverse \
      --height 60% \
      --border rounded \
      --border-label ' sesh ' \
      --border-label-pos 2 \
      --padding 1 \
      --margin 1 \
      --bind 'tab:down,btab:up' \
      --bind 'esc:abort'
  )"
}


# Yazi shell wrapper
function y() {
	local tmp="$(mktemp -t "yazi-cwd.XXXXXX")" cwd # @waiver TB-10: mktemp template
	yazi "$@" --cwd-file="$tmp"
	if cwd="$(command cat -- "$tmp")" && [ -n "$cwd" ] && [ "$cwd" != "$PWD" ]; then
		builtin cd -- "$cwd"
	fi
	rm -f -- "$tmp"
}

# Reload shell configuration files
reload() {
    # exec replaces current shell process — no hook duplication, pristine state
    if [ -n "$ZSH_VERSION" ]; then
        exec zsh -l
    else
        exec bash -l
    fi
}

# Shows installed packages in order of newest to oldest
packages-by-date() {
  pacman -Qi |
  grep '^\(Name\|Install Date\)\s*:' |
  cut -d ':' -f 2- |
  paste - - |
  while read pkg_name install_date
  do
  install_date=$(date --date="$install_date" -Iseconds)   
  echo "$install_date   $pkg_name"
  done | sort
}

# Common functions
zk() {
    echo -n "title: "
    read filename
    nvim ~/1-projects/vaults/sub0x_vault/0-zettel/"$filename".md
}

_znote() {
	local vault="${ZK_VAULT:-$HOME/1-projects/vaults/sub0x_vault}"
	local year today note tpl
	year=$(date +%Y)
	today=$(date +%Y-%m-%d)
	note="$vault/5-journal/$year/$today.md"
	tpl="$vault/6-templates/daily.md"

	if [[ ! -f "$note" ]] && [[ -f "$tpl" ]]; then
		local moment_re="<% moment(tp.file.title, 'YYYY-MM-DD').format(\"dddd, DD MMMM YYYY\") %>"
		local uuid
		uuid=$(uuidgen 2>/dev/null || cat /proc/sys/kernel/random/uuid)
		mkdir -p "$vault/5-journal/$year" || return 1
		sed -e "s|<% tp.file.title %>|$today|g" \
			-e "s|$moment_re|$(date +'%A, %d %B %Y')|" \
			-e "s|<% tp.date.now(\"YYYY-MM-DD\", -1) %>|$(date -d yesterday +%F)|" \
			-e "s|<% tp.date.now(\"YYYY-MM-DD\", +1) %>|$(date -d tomorrow +%F)|" \
			-e "s|^id: *$|id: $uuid|" \
			"$tpl" > "$note"
		if [[ ! -s "$note" ]]; then
			command rm -f "$note"
			echo "❌ Template render failed: $tpl" >&2
			return 1
		fi
	fi

	printf '%s' "$note"
}

_zbullet() {
	local note="$1" header="$2"
	shift 2

	if ! grep -qF "$header" "$note" 2>/dev/null; then
		echo "❌ No '$header' callout in $note" >&2
		return 1
	fi

	local block
	block=$(printf '%s\n' "$@")
	ZBULLET_BLOCK="$block" awk -v hdr="$header" '
		found { if ($0 == "- " || $0 == "- [ ] ") next; found = 0 }
		{ print }
		$0 == hdr && !done {
			printf "%s\n", ENVIRON["ZBULLET_BLOCK"]
			done = 1
			found = 1
		}
	' "$note" > "$note.tmp" && command mv -- "$note.tmp" "$note" || return 1

	echo "✅ Added $# item(s) to $(basename "$note")"
}

_zgocal_sync() {
	local kind="$1" note="$2"
	shift 2

	local gocal_bin="${GOCAL_BIN:-$(command -v gocal 2>/dev/null)}"
	if [[ -z "$gocal_bin" ]] && [[ -x "$HOME/1-projects/gocal-tui/bin/gocal" ]]; then
		gocal_bin="$HOME/1-projects/gocal-tui/bin/gocal"
	fi
	if [[ -z "$gocal_bin" ]]; then
		echo "⚠️  gocal not found; skipped task sync" >&2
		return 0
	fi

	local today
	today=$(date +%Y-%m-%d)
	local -a extra_flags=()
	if [[ "$kind" == 'zkl' ]]; then
		extra_flags=(--done)
	fi

	local synced=0 failed=0 item
	for item in "$@"; do
		if "$gocal_bin" quick \
			--calendar zettelkasten \
			--local \
			--session \
			"${extra_flags[@]}" \
			--tag zk \
			--tag "$kind" \
			--tag session \
			--note "Source: Obsidian [[$today]] ($kind) - $note" \
			"$item" >/dev/null; then
			((synced++))
		else
			((failed++))
		fi
	done

	if ((failed > 0)); then
		echo "⚠️  Synced $synced/$# item(s) to gocal ($failed failed)" >&2
		return 1
	fi
	echo "📅 Synced $synced item(s) to gocal (zettelkasten)"
}

_zingest() {
	local kind="$1" prompt="$2" header="$3" prefix="$4"
	shift 4

	local raw
	if (($# > 0)); then
		raw="$*"
	else
		printf '%s: ' "$prompt"
		IFS= read -r raw || return 1
	fi

	local nl=$'\n'
	local normalized="${raw//;/$nl}"
	local -a entries=()
	local -a bullets=()
	local part
	while IFS= read -r part; do
		part="${part#"${part%%[![:space:]]*}"}"
		part="${part%"${part##*[![:space:]]}"}"
		if [[ -n "$part" ]]; then
			entries+=("$part")
			bullets+=("$prefix$part")
		fi
	done <<< "$normalized"

	if ((${#entries[@]} == 0)); then
		echo "⚠️  Nothing to add" >&2
		return 1
	fi

	local note
	note=$(_znote) || return 1
	_zbullet "$note" "$header" "${bullets[@]}" || return 1
	_zgocal_sync "$kind" "$note" "${entries[@]}"
}

zkl() {
	_zingest 'zkl' 'Log' '> [!NOTE] Log' '- ' "$@"
}

zkt() {
	_zingest 'zkt' 'Task' '> [!tldr] Task' '- [ ] ' "$@"
}

create_daily_note() {
    nvim "$(_znote)"
}



# Environment variables
export EDITOR='nvim'
export BROWSER=zen-browser
export TERM=xterm-256color
export MANPAGER="nvim +Man!"
export VISUAL="$EDITOR"
export PAGER='less'
# FZF Configuration

# Default search command
export FZF_DEFAULT_COMMAND="fd --hidden --strip-cwd-prefix --exclude .git \
  --exclude node_modules --exclude .cache"

export FZF_DEFAULT_OPTS="
  --highlight-line
  --info=inline-right
  --ansi
  --layout=reverse
  --border=none
  --color=bg+:#272727
  --color=bg:#101010
  --color=border:#ffffff
  --color=fg:#b0b0b0
  --color=fg+:#ffffff
  --color=gutter:#101010
  --color=header:#ffffff
  --color=hl+:#d9ba73
  --color=hl:#d9ba73
  --color=info:#50585d
  --color=marker:#ff7676
  --color=pointer:#ffffff
  --color=prompt:#ffffff
  --color=query:#b0b0b0:regular
  --color=scrollbar:#b0b0b0
  --color=separator:#ffffff
  --color=spinner:#50585d
"

# Ctrl+F configuration (rebound from Ctrl+T for Atuin AI resume)
export FZF_CTRL_T_COMMAND="$FZF_DEFAULT_COMMAND"
export FZF_CTRL_T_OPTS="
  --tmux center,85%,80%
  --preview 'bat --style=numbers --color=always --line-range :500 {}'
  --preview-window 'right:60%:wrap'"

export FZF_ALT_C_COMMAND="fd --type=d --hidden --strip-cwd-prefix --exclude .git \
  --exclude node_modules"
export FZF_ALT_C_OPTS="
  --tmux center,85%,80%
  --preview 'eza --icons=always --tree --level=2 --color=always {}'
  --preview-window 'right:60%'"

fz() {
  local bind='enter:execute([[ $(file --mime-type -b {}) == application/pdf ]]'
  bind+=' && sioyek {} || nvim {})+abort'
  fzf \
    --preview "bat --color=always {}" \
    --bind "$bind" \
    "$@"
}

# Tmux popup configuration
export FZF_TMUX_OPTS="-p 90%,70% -w 90% -h 70%"

# XDG Base Directory specification
export XDG_CONFIG_HOME="${XDG_CONFIG_HOME:-$HOME/.config}"

# Path — single consolidated block
# Lazy cache ruby gem path (avoids subprocess on every shell init)
_gem_cache="$HOME/.cache/gem_user_dir"
if [[ ! -f "$_gem_cache" ]]; then
  mkdir -p "$HOME/.cache"
  ruby -e 'print Gem.user_dir' > "$_gem_cache" 2>/dev/null
fi
GEM_USER_DIR=$(<"$_gem_cache")

export GOPATH="$HOME/go"
# pi's FFF search: never index $HOME when pi launches from it
export FFF_ENABLE_HOME_SCAN=0
export DOTNET_ROOT="$HOME/.dotnet"
export FLYCTL_INSTALL="$HOME/.fly"
export PATH="\
$HOME/.local/share/mise/shims:\
$HOME/.local/bin:\
$HOME/.bend/bin:\
$HOME/.cargo/bin:\
$HOME/.npm-global/bin:\
$HOME/.atuin/bin:\
$HOME/.luarocks/bin:\
$HOME/.fly/bin:\
$HOME/.dotnet:$HOME/.dotnet/tools:\
$HOME/perl5/bin:\
$HOME/go/bin:\
${GOBIN:+$GOBIN:}\
$HOME/git-worktree-runner/bin:\
$HOME/dotfiles/scripts:\
$GEM_USER_DIR/bin:\
/var/lib/snapd/snap/bin:\
/usr/local/bin:/usr/local/sbin:\
/usr/bin:/usr/bin/site_perl:/usr/bin/vendor_perl:/usr/bin/core_perl:\
$PATH"

# Cargo env (sets CARGO_HOME etc)
. "$HOME/.cargo/env"

# Perl configuration
export PERL5LIB="$HOME/perl5/lib/perl5${PERL5LIB:+:${PERL5LIB}}"
export PERL_LOCAL_LIB_ROOT="$HOME/perl5${PERL_LOCAL_LIB_ROOT:+:${PERL_LOCAL_LIB_ROOT}}"
export PERL_MB_OPT="--install_base \"$HOME/perl5\""
export PERL_MM_OPT="INSTALL_BASE=$HOME/perl5"

# Aristotle API key for Lean proof automation
export ARISTOTLE_API_KEY="$(cat ~/.secrets/lean.txt 2>/dev/null)"

# Source additional configurations
if [ -f "$HOME/dotfiles/.env" ]; then
    while IFS= read -r _env_line || [ -n "$_env_line" ]; do
        case $_env_line in
            ''|'#'*) continue ;;
            *=*) export "${_env_line%%=*}=${_env_line#*=}" ;;
        esac
    done < "$HOME/dotfiles/.env"
    unset _env_line
fi

source ~/dotfiles/scripts/grep_open.sh

# mise: shims injected directly into PATH above (no eval subprocess)
[ -f ~/.secrets.sh ] && source ~/.secrets.sh

_zcompdump="${XDG_CACHE_HOME:-$HOME/.cache}/zsh/zcompdump-${ZSH_VERSION}"
declare -A ZINIT
ZINIT[ZCOMPDUMP_PATH]="$_zcompdump"

ZINIT_HOME="${XDG_DATA_HOME:-${HOME}/.local/share}/zinit/zinit.git"
if [[ ! -d "$ZINIT_HOME" ]]; then
  mkdir -p "$(dirname "$ZINIT_HOME")"
  git clone --depth=1 https://github.com/zdharma-continuum/zinit.git "$ZINIT_HOME"
fi
source "${ZINIT_HOME}/zinit.zsh"

HISTFILE=~/.zsh_history
HISTSIZE=10000
SAVEHIST=10000
setopt appendhistory
setopt hist_ignore_all_dups
setopt hist_ignore_space
setopt share_history
setopt autocd
setopt complete_in_word
setopt always_to_end

zinit ice blockf atpull'zinit creinstall -q .'
zinit light zsh-users/zsh-completions

autoload -Uz compinit
mkdir -p "${_zcompdump:h}"
if [[ -f "$_zcompdump" && -z $(find "$_zcompdump" -mtime +0 2>/dev/null) ]]; then
  compinit -C -d "$_zcompdump"
else
  compinit -d "$_zcompdump"
fi
zinit cdreplay -q

zstyle ':completion:*' use-cache on
zstyle ':completion:*' cache-path "${XDG_CACHE_HOME:-$HOME/.cache}/zsh/zcompcache"
zstyle ':completion:*' matcher-list \
  'm:{[:lower:][:upper:]}={[:upper:][:lower:]}' 'r:|=*' 'l:|=* r:|=*'
zstyle ':completion:*' list-colors "${(s.:.)LS_COLORS}"
zstyle ':completion:*' menu no
zstyle ':completion:*' special-dirs true
zstyle ':completion:*:cd:*' tag-order local-directories directory-stack path-directories
zstyle ':completion:*:*:*:*:processes' command "ps -u $USER -o pid,user,comm -w -w"
zstyle ':completion:*:descriptions' format '[%d]'

bindkey -e
bindkey '^[[H' beginning-of-line
bindkey '^[[F' end-of-line
bindkey '^[[3~' delete-char
bindkey '^[[1;5C' forward-word
bindkey '^[[1;5D' backward-word
bindkey '^[[Z' reverse-menu-complete

eval "$(fzf --zsh)"
zinit light Aloxaf/fzf-tab

zstyle ':fzf-tab:complete:cd:*' fzf-preview 'eza -1 --icons --color=always $realpath'
_ftb_preview='[[ -d $realpath ]] && eza -1 --icons --color=always $realpath'
_ftb_preview+=' || bat --color=always --line-range :100 $realpath 2>/dev/null'
zstyle ':fzf-tab:complete:*:*' fzf-preview "$_ftb_preview"
unset _ftb_preview
zstyle ':fzf-tab:*' switch-group ',' '.'
[[ -n "$TMUX" ]] && zstyle ':fzf-tab:*' fzf-command ftb-tmux-popup

zinit ice wait lucid
zinit snippet OMZL::git.zsh
zinit ice wait lucid atload"unalias gd 2>/dev/null; alias gs='git status --short'"
zinit snippet OMZP::git

zinit ice wait lucid atload'_zsh_autosuggest_start'
zinit light zsh-users/zsh-autosuggestions

zinit ice wait lucid
zinit light zdharma-continuum/fast-syntax-highlighting

eval "$(starship init zsh)"
unalias zi 2>/dev/null
eval "$(zoxide init zsh)"
eval "$(atuin init zsh --disable-up-arrow)"
bindkey -M emacs '^F' fzf-file-widget

bindkey -s '^Xgc' 'git commit -m ""\C-b'

typeset -U PATH path

export PATH="/home/m0xu/.synapse-system/bin:$PATH"

export BUN_INSTALL="$HOME/.bun"
export PATH="$BUN_INSTALL/bin:$PATH"
[ -s "/home/m0xu/.bun/_bun" ] && source "/home/m0xu/.bun/_bun"

export PATH="/home/m0xu/.pixi/bin:$PATH"
export PATH="$PATH:/home/m0xu/.turso"
export FLYCTL_INSTALL="/home/m0xu/.fly"
export PATH="$FLYCTL_INSTALL/bin:$PATH"

(
  if [[ -f "$_zcompdump" ]] &&
     [[ ! -f "${_zcompdump}.zwc" || "$_zcompdump" -nt "${_zcompdump}.zwc" ]]; then
    zcompile "$_zcompdump"
  fi
  if [[ ! -f ~/.zshrc.zwc || ~/.zshrc -nt ~/.zshrc.zwc ]]; then
    zcompile ~/.zshrc
  fi
) &!

# ─── Aliases ───
alias claude-mem='bun "/home/m0xu/.claude/plugins/marketplaces/thedotmack/plugin/scripts/worker-service.cjs"' # @waiver TB-09: single-quoted path cannot be wrapped

# ─── copyparty quick-share ───
share() {
  local dst=~/inbox ip
  ip=$(ip -4 -br addr show scope global | head -1 | awk '{print $3}' | cut -d/ -f1)
  local url="http://$ip:3923"
  for f in "$@"; do
    cp -r "$f" "$dst/" && echo "$url/$(basename "$f")"
  done
}

# ─── pi wrapper: restore powerline theme.json after updates ───
pi() {
  local src="$HOME/.pi/agent/extensions/powerline-footer/theme.json"
  local dst="$HOME/.npm-global/lib/node_modules/pi-powerline-footer/theme.json"
  command pi "$@"
  if [[ "$1" == update || "$1" == up* ]]; then
    if [[ -f "$src" ]]; then
      cp "$src" "$dst" 2>/dev/null
    fi
  fi
}


# Vite+ bin (https://viteplus.dev)
. "/home/m0xu/.config/vite-plus/env"


# Added by Antigravity CLI installer
export PATH="/home/m0xu/.local/bin:$PATH"
export PATH="/home/m0xu/.blood/bin:$PATH"
[[ -x /usr/lib/llvm22/bin/clang ]] && export BLOOD_CC="/usr/lib/llvm22/bin/clang"
