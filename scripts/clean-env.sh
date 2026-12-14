# shellcheck shell=sh
# The environment of the checks. .githooks/pre-push and scripts/check-commit.sh
# source this file.

# Run a command, for example make or go, in a clean environment, so that the
# settings of the shell and the values saved with go env -w cannot change the
# checks. Examples are GOFLAGS, GNUMAKEFLAGS and AGENT_TEAM_UPDATE_GOLDEN. The
# kept variables find the tools and the caches, or set how modules download, and
# do not change the result. GOWORK=off runs the checks in module mode, as in CI.
# scripts/check-commit.sh sets or unsets each kept variable that names a folder
# of the user, so handle a new one there too.
clean() {
	env -i ${PATH:+"PATH=$PATH"} ${HOME:+"HOME=$HOME"} ${TMPDIR:+"TMPDIR=$TMPDIR"} \
		${XDG_CACHE_HOME:+"XDG_CACHE_HOME=$XDG_CACHE_HOME"} \
		${GOPATH:+"GOPATH=$GOPATH"} ${GOCACHE:+"GOCACHE=$GOCACHE"} \
		${GOMODCACHE:+"GOMODCACHE=$GOMODCACHE"} ${GOTOOLCHAIN:+"GOTOOLCHAIN=$GOTOOLCHAIN"} \
		${GOPROXY:+"GOPROXY=$GOPROXY"} ${GOPRIVATE:+"GOPRIVATE=$GOPRIVATE"} \
		${GONOSUMDB:+"GONOSUMDB=$GONOSUMDB"} \
		${HTTP_PROXY:+"HTTP_PROXY=$HTTP_PROXY"} ${HTTPS_PROXY:+"HTTPS_PROXY=$HTTPS_PROXY"} \
		${NO_PROXY:+"NO_PROXY=$NO_PROXY"} ${http_proxy:+"http_proxy=$http_proxy"} \
		${https_proxy:+"https_proxy=$https_proxy"} ${no_proxy:+"no_proxy=$no_proxy"} \
		GOENV=off GOWORK=off "$@"
}
