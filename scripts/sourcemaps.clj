(ns sourcemaps
  (:require
   [babashka.fs :as fs]
   [clojure.string :as str]))

;; The server embeds its own source code so Sentry can show it in stack traces.
;; Go won't embed .go files from other packages, so every non-test source file
;; is copied into the embed directory with a .txt extension.
(def embed-dir "server/internal/source/embed")

(fs/delete-tree (str embed-dir "/server"))

(doseq [file (fs/glob "server" "**.{go,s}")
        :let [path (str file)]
        :when (and (not (str/ends-with? path "_test.go"))
                   (not (str/starts-with? path embed-dir)))]
  (let [output (str embed-dir "/" path ".txt")]
    (fs/create-dirs (fs/parent output))
    (fs/copy file output {:replace-existing true})))
