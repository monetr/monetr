(ns docs
  "Builds the documentation site, or runs its dev server."
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [util]))

(def output-dir "build/docs/out")

(defn git-branch []
  (util/output-of "git rev-parse --abbrev-ref HEAD"))

(defn build! []
  (shell {:extra-env {"GIT_BRANCH" (git-branch)
                      "OUTPUT_DIR" (str (fs/absolutize output-dir))}}
         "pnpm --dir docs exec rspress build")
  ;; GitHub pages skips underscore prefixed directories without this.
  (spit (str output-dir "/.nojekyll") ""))

(defn dev! []
  (shell {:dir "docs" :extra-env {"GIT_BRANCH" (git-branch)}}
         "pnpm exec rspress dev"))

(util/main!
 #(case (first *command-line-args*)
    "build" (build!)
    "dev"   (dev!)))
