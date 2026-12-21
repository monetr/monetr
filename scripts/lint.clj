(ns lint
  (:require
   [babashka.process :refer [shell]]
   [util]))

;; Linting was introduced at this commit, so unless --all is passed only the
;; files changed since then are linted.
(def changed-since
  ["--since=6173df2df49e0754f0a2b902a433c712e034e1e2" "--changed"])

;; golangci-lint was introduced after this commit, so unless --all is passed
;; only the lines changed since then are linted.
(def go-changed-since
  ["--new-from-rev=00325d192e90cd46902d9f4ea77836c9631a6c50"])

(defn lint! []
  (let [all?       (= "true" (util/usage "all"))
        changed    (when-not all? changed-since)
        go-changed (when-not all? go-changed-since)]
    (if (util/env "CI")
      (apply shell "pnpm exec biome ci --reporter=github --max-diagnostics=1000" changed)
      (do
        (shell "go fmt ./...")
        (apply shell "pnpm exec biome check --write --max-diagnostics=1000" changed)))
    ;; No --fix, even locally. golines fixes rewrite every long line in a file,
    ;; not just the changed ones, and those rewritten lines then count as new
    ;; for every other linter.
    (apply shell "golangci-lint run" go-changed)
    (shell "go mod tidy --diff")))

(util/main! lint!)
