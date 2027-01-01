(ns interface
  "Builds the interface, or runs it on its own against a remote API."
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [util]))

(defn build! []
  ;; Output files are hashed, so whatever the last build left behind is cleared
  ;; out first.
  (shell "git clean -f -X server/ui/static")
  ;; The release and revision end up in the Sentry config, CI passes the release
  ;; in and otherwise they come from git.
  (shell {:extra-env {"RELEASE_VERSION"  (util/release-version)
                      "RELEASE_REVISION" (util/release-revision)}}
         "pnpm --dir interface exec rsbuild build --mode production")
  (fs/create-dirs "server/ui/static/assets/resources"))

(defn lite! []
  (shell {:dir       "interface"
          :extra-env {"BABEL_DISABLE_CACHE"            "1"
                      "MONETR_DEVELOPMENT_LITE"        "true"
                      "MONETR_DEVELOPMENT_LITE_TARGET" (or (util/env "MONETR_DEVELOPMENT_LITE_TARGET") "my.monetr.dev")}}
         "pnpm exec rsbuild dev"))

(util/main!
 #(case (first *command-line-args*)
    "build" (build!)
    "lite"  (lite!)))
