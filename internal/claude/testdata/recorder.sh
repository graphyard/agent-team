#!/bin/sh
# The rm, git and env of the forms that recorderPath runs, by a link of that name.
# It does nothing but write down its folder, whether its output goes into a file, its
# name and its arguments.
out=none
[ -f /dev/fd/1 ] && out=file
printf '%s\0' =call= "$(pwd -P)" "$out" "${0##*/}" "$@" >>"$REC"
