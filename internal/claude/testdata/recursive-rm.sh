#!/bin/bash
# The rm of TestGuardRecursiveRemovalAgreesWithBash. It removes nothing: it adds
# its folder and each of its arguments to the file args of the form.
folder=$(pwd -P)
for arg in "$@"; do
	printf '%s\0' "$folder" "$arg"
done >>"$FORM/args"
