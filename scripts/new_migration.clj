(ns new-migration
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]])
  (:import
   [java.time LocalDate]
   [java.time.format DateTimeFormatter]))

(def migrations-dir "server/migrations/schema/pg")

(defn fail! [message]
  (binding [*out* *err*]
    (println message))
  (System/exit 1))

(defn next-counter
  "Migrations made on the same day are numbered 00 through 99, this finds the
  highest one used today and returns the next one."
  [today]
  (let [pattern (re-pattern (str today "(\\d{2})_.*"))
        counters (->> (fs/list-dir migrations-dir)
                      (keep #(second (re-matches pattern (str (fs/file-name %)))))
                      (map parse-long))]
    (if (seq counters)
      (inc (apply max counters))
      0)))

(let [migration-name (System/getenv "usage_name")
      today (.format (LocalDate/now) DateTimeFormatter/BASIC_ISO_DATE)
      counter (next-counter today)
      file (format "%s/%s%02d_%s.tx.up.sql" migrations-dir today counter migration-name)
      editor (not-empty (System/getenv "EDITOR"))]
  (when-not (re-matches #"[A-Za-z0-9_]+" migration-name)
    (fail! (str "Migration name \"" migration-name "\" may only contain letters, numbers and underscores")))
  (when (> counter 99)
    (fail! (str "There are already 100 migrations for " today)))
  (fs/create-file file)
  (println "Created" file)
  (if editor
    ;; Going through sh lets EDITOR include arguments, like "code --wait".
    (shell "sh -c" (str "exec " editor " \"$1\"") "sh" file)
    (println "EDITOR is not set, not opening the migration")))
