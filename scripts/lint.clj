(ns lint
  (:require
   [babashka.process :refer [shell]]
   [util]))

;; Linting was introduced at this commit, so unless --all is passed only the
;; files changed since then are linted.
(def changed-since
  ["--since=6173df2df49e0754f0a2b902a433c712e034e1e2" "--changed"])

(defn lint! []
  (let [changed (when-not (= "true" (util/usage "all")) changed-since)]
    (if (util/env "CI")
      (apply shell "pnpm exec biome ci --reporter=github --max-diagnostics=1000" changed)
      (do
        (shell "go fmt ./...")
        (apply shell "pnpm exec biome check --write --max-diagnostics=1000" changed)))
    (shell "go mod tidy --diff")))

(util/main! lint!)
