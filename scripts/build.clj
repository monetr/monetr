(ns build
  (:require
   [babashka.process :refer [shell]]
   [clojure.string :as str])
  (:import
   [java.time Instant]
   [java.time.temporal ChronoUnit]))

(defn env [k]
  (not-empty (System/getenv k)))

(defn output-of [& args]
  (->> args
       (apply shell {:out :string})
       :out
       str/trim))

(defn release-version
  "The version embedded in the binary, CI passes this in for releases and
  otherwise it comes from git."
  []
  (or (env "RELEASE_VERSION") (output-of "git describe --tag --dirty")))

(let [arch (or (env "GOARCH") (output-of "go env GOARCH"))
      tags (cond-> ["icons"]
             (not= "true" (env "usage_no_simple_icons"))
             (conj "simple_icons")

             (= "true" (env "usage_nosimd"))
             (conj "nosimd"))
      ldflags (cond-> ["-s" "-w"
                       "-X" (str "main.buildHost=" (or (env "BUILD_HOST") (output-of "uname -n")))
                       "-X" (str "main.release="   (release-version))
                       "-X" (str "main.revision="  (or (env "RELEASE_REVISION") (output-of "git rev-parse HEAD")))
                       "-X" (str "main.buildTime=" (.truncatedTo (Instant/now) ChronoUnit/SECONDS))]
                ;; Build type label embedded in the binary, the Dockerfile sets
                ;; this to "container".
                (env "MONETR_BUILD_TYPE")
                (conj "-X" (str "main.buildType=" (env "MONETR_BUILD_TYPE"))))
      ;; Nothing in monetr needs cgo, without it the binary is static and
      ;; cross compiles without a C toolchain.
      go-env {"CGO_ENABLED" "0" "GOARCH" arch}]
  (println "Building monetr with tags" (str/join "," tags) "for" arch)
  (shell {:extra-env go-env}
         "go build"
         (str "-tags=" (str/join "," tags))
         (str "-ldflags=" (str/join " " ldflags))
         "-o" "build/monetr" "./server/cmd"))
