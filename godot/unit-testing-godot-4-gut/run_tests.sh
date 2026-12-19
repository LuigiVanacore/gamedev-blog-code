#!/usr/bin/env bash
# Runs every test, and fails also when a test file was skipped.
#   GODOT=/path/to/godot ./run_tests.sh
set -euo pipefail

godot="${GODOT:-godot}"
rm -f results.xml

"$godot" --headless --path . --import
"$godot" --headless --path . -s res://addons/gut/gut_cmdln.gd \
	-gjunit_xml_file=res://results.xml

written=$(find tests -name 'test_*.gd' | wc -l)
ran=$(grep -c '<testsuite ' results.xml || true)
if [ "${ran:-0}" -ne "$written" ]; then
	echo "$written test files, but only ${ran:-0} ran" >&2
	exit 1
fi
echo "$ran test files, all of them ran"
