(ns run-tests
  "Runs the Go and interface tests together as Go test2json events for gotestsum."
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [pb pipeline process shell]]
   [clojure.java.io :as io]
   [clojure.string :as str]))

;; Both test suites run in parallel and write Go test2json events to stdout, this
;; is meant to be run by gotestsum with --raw-command so both show up in the
;; same output. `mise run test` does that, and these options come from its
;; usage spec:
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

(defn usage [k]
  (not-empty (System/getenv (str "usage_" k))))

(defn fail! [message]
  (binding [*out* *err*]
    (println message))
  (System/exit 1))

(defn shard-packages
  "Deals the Go packages out round robin and returns the ones for this shard."
  [shard shards]
  (let [packages (str/split-lines (:out (shell {:out :string} "go list github.com/monetr/monetr/server/...")))]
    (->> packages
         (keep-indexed (fn [i package]
                         (when (= shard (inc (mod i shards)))
                           package))))))

(let [name-filter (usage "filter")
      shard-flag (usage "shard")
      [_ shard shards] (some->> shard-flag (re-matches #"(\d+)/(\d+)") (map parse-long))
      _ (when (and shard-flag (not (and shard shards (<= 1 shard shards))))
          (fail! (str "--shard must be <i>/<n> with 1 <= i <= n, got " shard-flag)))
      parallel (parse-long (or (usage "parallel") "4"))
      _ (when-not (and parallel (pos? parallel))
          (fail! (str "--parallel must be at least 1, got " (usage "parallel"))))
      ;; rstest separates describe blocks and cases with " > ".
      rstest-filter (some-> name-filter (str/replace "/" " > "))
      go-packages (if shard
                    (shard-packages shard shards)
                    ["github.com/monetr/monetr/server/..."])
      ;; NO_COLOR turns off the colors in the test logs, gotestsum shows the
      ;; escape codes as is. The cgo resolver on macOS sometimes can't even
      ;; resolve localhost, the pure Go one can.
      go-env (cond-> {"NO_COLOR" "1"}
               (= "Mac OS X" (System/getProperty "os.name")) (assoc "GODEBUG" "netdns=go"))
      go-command (vec (concat ["go" "test" "-json" "-race" "-count=1" "-parallel" (str parallel)
                               "-cover" "-coverpkg=github.com/monetr/monetr/server/..."
                               (str "-coverprofile=" results-dir "/coverage.txt")]
                              (when name-filter ["-run" name-filter])
                              go-packages))
      rstest-command (vec (concat ["pnpm" "exec" "rstest" "run" "--passWithNoTests" "--coverage.enabled"]
                                  (when rstest-filter ["-t" rstest-filter])
                                  (when shard ["--shard" (str shard "/" shards)])))
      ;; The reporter in interface/test2json.reporter.ts writes the Go events
      ;; piped into rstest's stdin out alongside its own. Having a single writer
      ;; means large events from either side can never get split and
      ;; interleaved mid-line.
      rstest-options {:dir       "interface"
                      :err       :inherit
                      :extra-env {"NO_COLOR"                "1"
                                  "TEST2JSON"               "1"
                                  "TEST2JSON_FORWARD_STDIN" "1"
                                  "TEST2JSON_FILTER"        (or rstest-filter "")
                                  "RSTEST_COVERAGE_DIR"     (str results-dir "/interface/coverage")}}
      _ (fs/create-dirs results-dir)
      ;; A shard can end up with no Go packages when there are more shards than
      ;; packages, go test would test the current directory instead, so only
      ;; rstest runs and its stdin is closed right away.
      processes (if (seq go-packages)
                  (pipeline (apply pb {:err :inherit :extra-env go-env} go-command)
                            (apply pb rstest-options rstest-command))
                  [(apply process (assoc rstest-options :in "") rstest-command)])]
  ;; rsbuild.config.ts prints a banner on stdout when it loads, so only lines
  ;; that look like JSON are kept, gotestsum would count anything else as an
  ;; error.
  (with-open [reader (io/reader (:out (last processes)))]
    (doseq [line (line-seq reader)
            :when (str/starts-with? line "{")]
      (println line)
      (flush)))
  (System/exit (if (every? (comp zero? :exit deref) processes) 0 1)))
