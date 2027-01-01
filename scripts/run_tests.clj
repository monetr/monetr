(ns run-tests
  "Runs the Go and interface tests together as Go test2json events for gotestsum."
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [process shell]]
   [clojure.java.io :as io]
   [clojure.string :as str]
   [util]))

;; Both test suites run in parallel and write Go test2json events to stdout, the
;; run argument does that and without it this runs itself with run under
;; gotestsum's --raw-command so both show up in the same output. `mise run test`
;; does that, and these options come from its usage spec:
;;
;; --filter <regex>  Only run tests whose name matches. Uses Go's -run rules on
;;                   both sides: "/" separates levels, so "Foo/bar" is a
;;                   top-level test matching Foo with a subtest matching bar,
;;                   and "/bar" is a subtest matching bar under anything. For
;;                   rstest a "/" becomes " > " between describe blocks and
;;                   cases. Go writes spaces in names as "_", rstest keeps them
;;                   as spaces, so use "." or "[ _]" to match one. Matching is
;;                   case sensitive on both sides, "(?i:...)" works in both.
;; --shard <i>/<n>   Only run the i-th of n shards, counted from 1. Go packages
;;                   are dealt out round robin, rstest shards its spec files
;;                   with its own --shard.
;; --parallel <n>    How many t.Parallel() tests go test runs at once within
;;                   each package. Packages themselves still run up to
;;                   GOMAXPROCS at a time, and every test opens its own
;;                   database pool, so raising this can run into Postgres'
;;                   max_connections.

(def results-dir (str (fs/absolutize "build/tests")))

(defn parse-options
  "Reads the options mise passes in from the usage spec, exiting when one of them
  doesn't make sense."
  []
  (let [shard-flag (util/usage "shard")
        [_ shard shards] (some->> shard-flag (re-matches #"(\d+)/(\d+)") (map parse-long))
        parallel (some-> (util/usage "parallel") parse-long)]
    (when (and shard-flag (not (and shard shards (<= 1 shard shards))))
      (util/fail! (str "--shard must be <i>/<n> with 1 <= i <= n, got " shard-flag)))
    (when-not (and parallel (pos? parallel))
      (util/fail! (str "--parallel must be at least 1, got " (util/usage "parallel"))))
    {:name-filter (util/usage "filter")
     :shard       shard
     :shards      shards
     :parallel    parallel}))

(defn go-packages
  "Every Go package, or when sharding, the ones dealt round robin to this shard."
  [shard shards]
  (let [packages (str/split-lines (util/output-of "go list github.com/monetr/monetr/server/..."))]
    (if shard
      (keep-indexed (fn [i package]
                      (when (= shard (inc (mod i shards)))
                        package))
                    packages)
      packages)))

(defn tags-for
  "Build tags a package has to be tested with. The application tests build the
  server without the embedded UI, which only exists once the interface has been
  built."
  [package]
  (when (str/ends-with? package "/server/application")
    "noui"))

(defn run-tests! []
  (let [{:keys [name-filter shard shards parallel]} (parse-options)
        ;; rstest separates describe blocks and cases with " > ".
        rstest-filter (some-> name-filter (str/replace "/" " > "))
        ;; NO_COLOR turns off the colors in the test logs, gotestsum shows the
        ;; escape codes as is. The cgo resolver on macOS sometimes can't even
        ;; resolve localhost, the pure Go one can.
        go-env (cond-> {"NO_COLOR" "1"}
                 (= "Mac OS X" (System/getProperty "os.name"))
                 (assoc "GODEBUG" "netdns=go"))
        ;; go test takes one set of build tags, so each set gets its own run and
        ;; its own coverage profile. A shard can end up with no Go packages when
        ;; there are more shards than packages, then there are no runs at all.
        go-commands (for [[tags packages]
                          (sort-by
                           (comp str key)
                           (group-by tags-for (go-packages shard shards)))]
                      (concat ["go" "test"
                               "-json"
                               "-race"
                               "-count=1"
                               "-parallel" (str parallel)
                               "-cover" "-coverpkg=github.com/monetr/monetr/server/..."
                               (str "-coverprofile=" results-dir "/coverage" (when tags (str "-" tags)) ".txt")]
                              (when tags ["-tags" tags])
                              (when name-filter ["-run" name-filter])
                              packages))
        rstest-command (concat ["pnpm" "exec" "rstest" "run" "--passWithNoTests" "--coverage.enabled"]
                               (when rstest-filter ["-t" rstest-filter])
                               (when shard ["--shard" (str shard "/" shards)]))
        ;; The reporter in interface/test2json.reporter.ts writes the Go events
        ;; piped into rstest's stdin out alongside its own. Having a single writer
        ;; means large events from either side can never get split and interleaved
        ;; mid-line. The Go runs happen one after the other so their events don't
        ;; get mixed together on the way in either.
        rstest-options {:dir       "interface"
                        :err       :inherit
                        :extra-env {"NO_COLOR"                "1"
                                    "TEST2JSON"               "1"
                                    "TEST2JSON_FORWARD_STDIN" "1"
                                    "TEST2JSON_FILTER"        (or rstest-filter "")
                                    "RSTEST_COVERAGE_DIR"     (str results-dir "/interface/coverage")}}
        _ (fs/create-dirs results-dir)
        rstest (apply process rstest-options rstest-command)
        go-exits (future
                   (with-open [rstest-in (:in rstest)]
                     (mapv (fn [command]
                             (let [go (apply process {:err :inherit :extra-env go-env} command)]
                               (io/copy (:out go) rstest-in)
                               (:exit @go)))
                           go-commands)))]
    ;; rsbuild.config.ts prints a banner on stdout when it loads, so only lines
    ;; that look like JSON are kept, gotestsum would count anything else as an
    ;; error.
    (with-open [reader (io/reader (:out rstest))]
      (doseq [line (line-seq reader)
              :when (str/starts-with? line "{")]
        (println line)
        (flush)))
    (System/exit (if (every? zero? (conj @go-exits (:exit @rstest))) 0 1))))

(defn gotestsum!
  "Runs this script again under gotestsum, which shows the events it writes."
  []
  ;; On GitHub Actions gotestsum swaps testname for its github-actions format,
  ;; which prints every test's output in a collapsed group even when it passes.
  ;; Hiding GITHUB_ACTIONS keeps testname, which only prints output for
  ;; failures, and since that also turns off its CI color detection, color is
  ;; forced back on there.
  (apply shell {:env (dissoc (into {} (System/getenv)) "GITHUB_ACTIONS")}
         (concat ["gotestsum"]
                 (when (util/env "GITHUB_ACTIONS") ["--no-color=false"])
                 ["--format" "testname"
                  "--junitfile" "build/tests/junit.xml"
                  "--raw-command" "--" "bb" "scripts/run_tests.clj" "run"])))

(util/main!
 #(if (= "run" (first *command-line-args*))
    (run-tests!)
    (gotestsum!)))
