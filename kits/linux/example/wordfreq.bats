#!/usr/bin/env bats
# The tests of wordfreq.sh, by bats with its libraries bats-support and bats-assert.

setup() {
	bats_load_library bats-support
	bats_load_library bats-assert
}

@test "counts the words of a file, most frequent first" {
	run ./wordfreq.sh -n 3 text.txt
	assert_success
	assert_output "the 6
cat 3
dog 3"
}

@test "reads its standard input with no file" {
	run bash -c 'printf "b a b\n" | ./wordfreq.sh'
	assert_success
	assert_output "b 2
a 1"
}

@test "refuses a count that is not a positive number" {
	run ./wordfreq.sh -n 0 text.txt
	assert_failure 2
	assert_output --partial "positive number"
}

@test "fails on a file it cannot read" {
	run ./wordfreq.sh missing.txt
	assert_failure 1
	assert_output --partial "cannot read 'missing.txt'"
}
