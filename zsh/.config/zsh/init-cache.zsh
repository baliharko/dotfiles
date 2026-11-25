# Rebuild in a subshell: generator environment changes must not escape.
# A failed generator or invalid zsh leaves the previous cache untouched.
_zsh_write_init_cache() (
  local cache=$1 generator=$2 temporary
  umask 077
  command mkdir -p -- "${cache:h}" || return
  temporary="$(command mktemp "${cache}.XXXXXXXX")" || return
  trap 'command rm -f -- "$temporary"' EXIT
  trap 'exit 129' HUP
  trap 'exit 130' INT
  trap 'exit 143' TERM
  "$generator" >| "$temporary" || return
  /bin/zsh -fn "$temporary" || return
  command mv -f -- "$temporary" "$cache"
)
