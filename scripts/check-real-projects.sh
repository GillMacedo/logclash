#!/bin/sh
# Runs logclash on public open-source Go projects at fixed commits and saves
# the output in examples/real-projects/. Needs git and network access (it
# clones the projects and go list downloads their modules). Run from the
# repository root: sh scripts/check-real-projects.sh
set -eu

root=$(pwd)
out="$root/examples/real-projects"
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
go build -o "$work/logclash" ./plugin/scripts

check() {
	name=$1 repo=$2 commit=$3
	shift 3
	git init -q "$work/$name"
	git -C "$work/$name" fetch -q --depth 1 "https://github.com/$repo" "$commit"
	git -C "$work/$name" checkout -q FETCH_HEAD
	echo "== $repo $commit"
	(cd "$work/$name" && GOFLAGS=-mod=mod "$work/logclash" "$@" > "$out/$name.txt" 2>&1) || true
	head -n 3 "$out/$name.txt"
}

check caddy caddyserver/caddy 23ef0d17ecbf79da414e48e2918886d4d1356d34
check alertmanager prometheus/alertmanager a7725e6b846fbc4be201091264c3e3114ce8c98c
check alertmanager-core prometheus/alertmanager a7725e6b846fbc4be201091264c3e3114ce8c98c \
	./dispatch/... ./notify/... ./silence/... ./cluster/... ./inhibit/... ./nflog/... ./provider/... ./store/... ./timeinterval/... ./featurecontrol/...
check node_exporter prometheus/node_exporter 84e12f95bc6028fc87526b4e23087ae0c9d91309
check pushgateway prometheus/pushgateway 2ae9d62ba059d6aa7d3cc9f209797f38e4982977
check blackbox_exporter prometheus/blackbox_exporter f3fc9a92b882d4367383e9fa3ff9b9add6135ccb
check statsd_exporter prometheus/statsd_exporter 637145b77171a9cacd515cabdf9418c5a5840a7d
check mysqld_exporter prometheus/mysqld_exporter bf6175f30f44b8043c3cb8d71c63f8758768c7da
