(ns check-fourier
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [clojure.string :as str]))

(def calc-dir "server/internal/calc")

(defn check!
  "Regenerates the fourier tables into a temp file with the same arguments as the
  go:generate line in fourier.go, and diffs them against the checked in file.
  Returns the exit code."
  []
  (let [tables (str (fs/create-temp-file))]
    (try
      (shell {:dir       calc-dir
              :extra-env {"GOARCH" "amd64" "GOAMD64" "v1"}}
             "go run ./gen -size 4096 -output" tables)
      (let [{:keys [exit]} (shell {:dir calc-dir :continue true} "diff -u fourier_twiddles_amd64.s" tables)]
        (when-not (zero? exit)
          (binding [*out* *err*]
            (println "fourier_twiddles_amd64.s is out of date, run: mise run gen:fourier")))
        exit)
      (finally
        (fs/delete-if-exists tables)))))

;; The tables have to come from an amd64 build of gen/main.go, other hosts can
;; only run that through an emulator so they skip the check.
(if (not= "x86_64" (str/trim (:out (shell {:out :string} "uname -m"))))
  (println "Skipping, the fourier tables can only be checked on an x86_64 host")
  (System/exit (check!)))
