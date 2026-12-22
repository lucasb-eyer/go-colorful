#!/bin/sh
# Adds the row labels to the images that colorblend.go writes to this directory.
# Needs ImageMagick 7. Run it once after each run of colorblend.go:
#
#	cd doc/colorblend && go run . && ./label.sh
set -eu
cd "$(dirname "$0")"

for file in colorblend.png clamped.png; do
	set --
	y=14
	for label in "HSV" "CIE-Luv" "RGB" "CIE-Lab" "CIE-LCh (HCL)" "Oklab" "Oklch"; do
		set -- "$@" -annotate "+20+$y" "$label"
		y=$((y + 40))
	done
	# Stripping the metadata keeps the output the same from run to run.
	magick "$file" -font DejaVu-Sans -pointsize 16 -fill black -gravity NorthWest \
		"$@" -strip "$file"
done
