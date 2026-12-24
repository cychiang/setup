#!/bin/sh
# Checks App Store screenshots and previews against a list of expected files
# and ends with one PASS or FAIL line. It never passes a file it could not check.
#
# Usage: check-media.sh <media folder> <list file>
# List:  one file per line, relative to the media folder; '#' lines are comments. Paths have no spaces.
#          <path>  image  <W>x<H>
#          <path>  video  <W>x<H>  <min>-<max seconds>  <max fps>  <codec>
#        Take the numbers from Apple's specification pages.
# Needs: sips (macOS) for images, ffprobe for videos.
set -u

[ $# -eq 2 ] || { echo "usage: check-media.sh <media folder> <list file>"; exit 2; }
dir=${1%/}
list=$2
[ -d "$dir" ] || { echo "FAIL: no folder $dir"; exit 1; }
[ -f "$list" ] || { echo "FAIL: no list file $list"; exit 1; }

set -f # list paths are not globs
problems=0
images=0
videos=0
problem() {
	echo "  $1: $2"
	problems=$((problems + 1))
}

listed=$(mktemp)
trap 'rm -f "$listed"' EXIT

while IFS= read -r line || [ -n "$line" ]; do
	case $line in '' | '#'*) continue ;; esac
	# shellcheck disable=SC2086
	set -- $line
	path=$1 kind=${2:-} size=${3:-}
	case $path in /* | ../* | */../* | */.. | ..)
		problem "$path" "is outside the media folder"
		continue
		;;
	esac
	if grep -qxF "$path" "$listed"; then
		problem "$path" "is listed twice"
		continue
	fi
	echo "$path" >>"$listed"
	file="$dir/$path"
	want_w=${size%x*} want_h=${size#*x}
	case "$want_w$want_h" in '' | *[!0-9]*) want_w="" ;; esac
	if [ -z "$want_w" ] || [ -z "$want_h" ]; then
		problem "$path" "bad list line: size '$size' is not <W>x<H>"
		continue
	fi
	if [ -L "$file" ]; then
		problem "$path" "is a symbolic link; put the file itself in the folder"
		continue
	fi
	if [ ! -f "$file" ]; then
		problem "$path" "missing"
		continue
	fi
	case $kind in
	image)
		images=$((images + 1))
		case $path in *.png | *.jpg | *.jpeg) ;; *)
			problem "$path" "not a .png, .jpg or .jpeg file"
			continue
			;;
		esac
		if ! command -v sips >/dev/null 2>&1; then
			problem "$path" "cannot check: sips is not installed (it ships with macOS)"
			continue
		fi
		info=$(sips -g pixelWidth -g pixelHeight -g hasAlpha -g format "$file" 2>/dev/null)
		w=$(echo "$info" | awk '/pixelWidth:/ {print $2}')
		h=$(echo "$info" | awk '/pixelHeight:/ {print $2}')
		alpha=$(echo "$info" | awk '/hasAlpha:/ {print $2}')
		format=$(echo "$info" | awk '/format:/ {print $2}')
		case "$w$h" in '' | *[!0-9]*) w="" ;; esac
		case $alpha in yes | no) ;; *) alpha="" ;; esac
		if [ -z "$w" ] || [ -z "$alpha" ]; then
			problem "$path" "cannot check: sips could not read it"
			continue
		fi
		[ "$w" = "$want_w" ] && [ "$h" = "$want_h" ] || problem "$path" "is ${w}x${h}, want $size"
		[ "$alpha" = no ] || problem "$path" "has an alpha channel"
		case $format in png | jpeg) ;; *) problem "$path" "is ${format:-of unknown format} inside, not PNG or JPEG" ;; esac
		;;
	video)
		videos=$((videos + 1))
		length=${4:-} fps=${5:-} codec=${6:-}
		min=${length%-*} max=${length#*-}
		case "$min:$max:$fps" in *[!0-9.:]* | :* | *::* | *:) codec="" ;; esac
		if [ -z "$codec" ]; then
			problem "$path" "bad list line: a video needs size, <min>-<max> seconds, max fps and codec"
			continue
		fi
		if ! command -v ffprobe >/dev/null 2>&1; then
			problem "$path" "cannot check: ffprobe is not installed"
			continue
		fi
		info=$(ffprobe -v error -select_streams v:0 \
			-show_entries stream=codec_name,width,height,avg_frame_rate \
			-show_entries format=duration -of default=noprint_wrappers=1 "$file" 2>/dev/null)
		get() { echo "$info" | sed -n "s/^$1=//p" | head -1; }
		w=$(get width) h=$(get height) c=$(get codec_name) r=$(get avg_frame_rate) d=$(get duration)
		case "$w$h" in '' | *[!0-9]*) w="" ;; esac
		case $d in '' | *[!0-9.]*) d="" ;; esac
		case $r in '' | *[!0-9/]*) r="" ;; esac
		if [ -z "$w" ] || [ -z "$c" ] || [ -z "$r" ] || [ -z "$d" ]; then
			problem "$path" "cannot check: ffprobe could not read it"
			continue
		fi
		[ "$w" = "$want_w" ] && [ "$h" = "$want_h" ] || problem "$path" "is ${w}x${h}, want $size"
		[ "$c" = "$codec" ] || problem "$path" "codec is $c, want $codec"
		echo "$r $fps" | awk '{split($1, f, "/"); r = f[2] ? f[1] / f[2] : f[1]; exit !(r > 0 && r <= $2 + 0.001)}' ||
			problem "$path" "frame rate is $r, want at most $fps"
		echo "$d $min $max" | awk '{exit !($1 >= $2 && $1 <= $3)}' ||
			problem "$path" "is $d seconds long, want $min to $max"
		;;
	*)
		problem "$path" "unknown kind '$kind' in the list, want image or video"
		;;
	esac
done <"$list"

list_abs=$(cd "$(dirname "$list")" && pwd)/$(basename "$list")
found=$(cd "$dir" && find . ! -type d ! -name .DS_Store | sed 's|^\./||' | sort)
echo "$found" | while IFS= read -r f; do
	[ -n "$f" ] || continue
	[ "$(cd "$dir" && pwd)/$f" = "$list_abs" ] && continue
	grep -qxF "$f" "$listed" || echo "  $f: not in the list"
done >"$listed.extra"
extra=$(grep -c . "$listed.extra")
cat "$listed.extra"
rm -f "$listed.extra"
problems=$((problems + extra))

if [ "$problems" -gt 0 ]; then
	echo "FAIL: $problems problems in $images images and $videos videos"
	exit 1
fi
if [ $((images + videos)) -eq 0 ]; then
	echo "FAIL: the list names no files"
	exit 1
fi
echo "PASS: $images images and $videos videos match the list. Now look at one image per device size and language."
