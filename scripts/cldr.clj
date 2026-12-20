(ns cldr
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [util]))

;; renovate: datasource=github-tags depName=unicode-org/cldr-json
(def cldr-version "49.0.0")

(def checkout-dir "build/cldr-json")
(def sources-dir "server/currency/sources")

;; monetr only needs a tiny part of the CLDR dataset for currency stuff. So
;; instead of cloning all of cldr-json (its huge) do a shallow sparse clone of
;; just the files we need, then cldrgen squashes the per-locale data down into a
;; single file.
(defn generate! []
  (fs/delete-tree checkout-dir)
  (shell "git -c advice.detachedHead=false clone --quiet --depth 1 --branch" cldr-version
         "--filter=blob:none" "--sparse" "https://github.com/unicode-org/cldr-json.git" checkout-dir)
  ;; currencies.json and numbers.json only exist in the per-locale
  ;; cldr-numbers-full folders so we don't need the full path.
  (shell "git -C" checkout-dir "sparse-checkout" "set" "--no-cone"
         "/cldr-json/cldr-core/supplemental/currencyData.json"
         "/cldr-json/cldr-core/supplemental/likelySubtags.json"
         "/cldr-json/cldr-core/supplemental/parentLocales.json"
         "currencies.json"
         "numbers.json")
  (doseq [file ["currencyData.json" "likelySubtags.json"]]
    (fs/copy (str checkout-dir "/cldr-json/cldr-core/supplemental/" file) sources-dir {:replace-existing true}))
  (println "Generating CLDR" cldr-version "currency data")
  (shell {:dir "server/currency"}
         "go run ./internal/cldrgen -cldr" (str (fs/absolutize checkout-dir))
         "-output" "sources/currencyNames.json"))

(util/main! generate!)
