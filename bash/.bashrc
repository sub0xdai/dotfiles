
# If not running interactively, don't do anything
[[ $- != *i* ]] && return

# PATH essentials
export PATH="$HOME/.local/share/mise/shims:\
$HOME/.local/bin:\
$HOME/.npm-global/bin:\
$HOME/.cargo/bin:\
$HOME/go/bin:\
$HOME/dotfiles/scripts:$PATH"

export EDITOR='nvim'
export VISUAL="$EDITOR"
export PAGER='less'

shopt -s autocd cdspell dirspell

[ -r /usr/share/bash-completion/bash_completion ] && . /usr/share/bash-completion/bash_completion
[[ -f ~/.bash-preexec.sh ]] && source ~/.bash-preexec.sh
eval "$(starship init bash)"
eval "$(zoxide init bash)"
eval "$(atuin init bash)"

# secrets — non-version-controlled
[ -f ~/.secrets.sh ] && source ~/.secrets.sh


# Added by Antigravity CLI installer
export PATH="/home/m0xu/.local/bin:$PATH"
export PATH="/home/m0xu/.blood/bin:$PATH"
[[ -x /usr/lib/llvm22/bin/clang ]] && export BLOOD_CC="/usr/lib/llvm22/bin/clang"
