(ns new-migration
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [util])
  (:import
   [java.time LocalDate]
   [java.time.format DateTimeFormatter]))

(def migrations-dir "server/migrations/schema/pg")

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

(defn create! []
  (let [migration-name (util/usage "name")
        today (.format (LocalDate/now) DateTimeFormatter/BASIC_ISO_DATE)
        counter (next-counter today)
        file (format "%s/%s%02d_%s.tx.up.sql" migrations-dir today counter migration-name)
        editor (util/env "EDITOR")]
    (when-not (some->> migration-name (re-matches #"[A-Za-z0-9_]+"))
      (util/fail! (str "Migration name \"" migration-name "\" may only contain letters, numbers and underscores")))
    (when (> counter 99)
      (util/fail! (str "There are already 100 migrations for " today)))
    (fs/create-file file)
    (println "Created" file)
    (if editor
      ;; Going through sh lets EDITOR include arguments, like "code --wait".
      (shell "sh -c" (str "exec " editor " \"$1\"") "sh" file)
      (println "EDITOR is not set, not opening the migration"))))

(util/main! create!)
