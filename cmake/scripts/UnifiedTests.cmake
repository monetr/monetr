# Runs the Go tests, the interface tests and the docs tests in parallel, all
# producing Go test2json events on stdout. Meant to be run by gotestsum via --raw-command so
# both show up in the same output:
#
#   gotestsum --format testname --raw-command -- cmake -P cmake/scripts/UnifiedTests.cmake [options]
#
# Options:
#
#   --filter=<regex>  Only run tests whose name matches. Uses Go's -run rules on
#                     both sides: "/" separates levels, so "Foo/bar" is a
#                     top-level test matching Foo with a subtest matching bar,
#                     and "/bar" is a subtest matching bar under anything. For
#                     rstest a "/" becomes " > " between describe blocks and
#                     cases. Go writes spaces in names as "_", rstest keeps them
#                     as spaces, so use "." or "[ _]" to match one. Matching is
#                     case sensitive on both sides, "(?i:...)" works in both.
#   --shard=<i>/<n>   Only run the i-th of n shards, counted from 1. Go
#                     packages are dealt out round robin, rstest shards its
#                     spec files with its own --shard.
#   --parallel=<n>    How many t.Parallel() tests go test runs at once within
#                     each package, defaults to 4. Packages themselves still
#                     run up to GOMAXPROCS at a time, and every test opens its
#                     own database pool, so raising this can run into
#                     Postgres' max_connections.
#
# Every COMMAND in a single execute_process starts at the same time as a
# pipeline, which is what gets these running in parallel:
#
#   go test -json | rstest (interface) | rstest (docs) | grep
#
# Each stage's events are piped into the next rstest, where the reporter in
# interface/test2json.reporter.ts writes them out line by line alongside its
# own events. Having a single writer at the end means large events from any
# stage can never get split and interleaved mid-line.
#
# --filter and --shard apply to both rstest runs. The docs only have one spec
# file, so with --shard it lands in a single shard.
#
# rsbuild.config.ts prints a banner on stdout when it loads, so grep only keeps
# lines that look like JSON, gotestsum would count anything else as an error.
# It's line buffered so events still stream live instead of showing up in
# chunks.

get_filename_component(SOURCE_DIR "${CMAKE_CURRENT_LIST_DIR}/../.." ABSOLUTE)

# Everything after the script path is ours.
set(FILTER "")
set(SHARD_INDEX "")
set(SHARD_COUNT "")
set(PARALLEL 4)
set(SCRIPT_ARGS_START -1)
math(EXPR LAST_ARG "${CMAKE_ARGC} - 1")
foreach(I RANGE 1 ${LAST_ARG})
  if("${CMAKE_ARGV${I}}" STREQUAL "-P")
    math(EXPR SCRIPT_ARGS_START "${I} + 2")
    break()
  endif()
endforeach()
if(SCRIPT_ARGS_START GREATER 0 AND NOT SCRIPT_ARGS_START GREATER LAST_ARG)
  foreach(I RANGE ${SCRIPT_ARGS_START} ${LAST_ARG})
    set(ARG "${CMAKE_ARGV${I}}")
    if(ARG MATCHES "^--filter=(.*)$")
      set(FILTER "${CMAKE_MATCH_1}")
    elseif(ARG MATCHES "^--shard=([0-9]+)/([0-9]+)$")
      set(SHARD_INDEX "${CMAKE_MATCH_1}")
      set(SHARD_COUNT "${CMAKE_MATCH_2}")
      if(SHARD_COUNT LESS 1 OR SHARD_INDEX LESS 1 OR SHARD_INDEX GREATER SHARD_COUNT)
        message(FATAL_ERROR "--shard must be <i>/<n> with 1 <= i <= n, got ${ARG}")
      endif()
    elseif(ARG MATCHES "^--parallel=([0-9]+)$")
      set(PARALLEL "${CMAKE_MATCH_1}")
      if(PARALLEL LESS 1)
        message(FATAL_ERROR "--parallel must be at least 1, got ${ARG}")
      endif()
    else()
      message(FATAL_ERROR "Unknown argument: ${ARG}\nUsage: [--filter=<regex>] [--shard=<i>/<n>] [--parallel=<n>]")
    endif()
  endforeach()
endif()

set(GO_ARGS -json -race -cover -coverpkg=github.com/monetr/monetr/server/... -count=1 -parallel ${PARALLEL})
set(RSTEST_ARGS run --passWithNoTests)
set(RSTEST_FILTER "")
if(NOT FILTER STREQUAL "")
  list(APPEND GO_ARGS -run "${FILTER}")
  string(REPLACE "/" " > " RSTEST_FILTER "${FILTER}")
  list(APPEND RSTEST_ARGS -t "${RSTEST_FILTER}")
endif()

if(SHARD_COUNT STREQUAL "")
  set(GO_PACKAGES github.com/monetr/monetr/server/...)
else()
  list(APPEND RSTEST_ARGS --shard "${SHARD_INDEX}/${SHARD_COUNT}")
  execute_process(
    COMMAND go -C ${SOURCE_DIR} list github.com/monetr/monetr/server/...
    OUTPUT_VARIABLE ALL_PACKAGES
    OUTPUT_STRIP_TRAILING_WHITESPACE
    COMMAND_ERROR_IS_FATAL ANY
  )
  string(REPLACE "\n" ";" ALL_PACKAGES "${ALL_PACKAGES}")
  set(GO_PACKAGES)
  set(I 0)
  foreach(PACKAGE IN LISTS ALL_PACKAGES)
    math(EXPR SHARD "${I} % ${SHARD_COUNT} + 1")
    if(SHARD EQUAL SHARD_INDEX)
      list(APPEND GO_PACKAGES ${PACKAGE})
    endif()
    math(EXPR I "${I} + 1")
  endforeach()
endif()

# A shard can end up with no Go packages when there are more shards than
# packages, go test would test the current directory instead, so run nothing.
# NO_COLOR turns off the colors in the test logs, gotestsum shows the escape
# codes as is.
if(GO_PACKAGES)
  set(GO_COMMAND ${CMAKE_COMMAND} -E env NO_COLOR=1 -- go -C ${SOURCE_DIR} test ${GO_ARGS} ${GO_PACKAGES})
else()
  set(GO_COMMAND ${CMAKE_COMMAND} -E true)
endif()

# rstest is installed per workspace package, so each run has to happen from
# inside its package with pnpm --dir.
set(RSTEST_ENV ${CMAKE_COMMAND} -E env
  NO_COLOR=1
  TEST2JSON=1
  TEST2JSON_FORWARD_STDIN=1
  "TEST2JSON_FILTER=${RSTEST_FILTER}"
  --
)

execute_process(
  COMMAND ${GO_COMMAND}
  COMMAND ${RSTEST_ENV} pnpm --dir ${SOURCE_DIR}/interface exec rstest ${RSTEST_ARGS}
  COMMAND ${RSTEST_ENV} pnpm --dir ${SOURCE_DIR}/docs exec rstest ${RSTEST_ARGS}
  COMMAND grep --line-buffered "^{"
  WORKING_DIRECTORY ${SOURCE_DIR}
  RESULTS_VARIABLE RESULTS
)

foreach(RESULT IN LISTS RESULTS)
  if(NOT RESULT EQUAL 0)
    cmake_language(EXIT 1)
  endif()
endforeach()
