(ns build
  (:require
   [babashka.process :refer [shell]]
   [clojure.string :as str]
   [util])
  (:import
   [java.time Instant]
   [java.time.temporal ChronoUnit]))

(defn build! []
  (let [arch (or (util/env "GOARCH") (util/output-of "go env GOARCH"))
        tags (cond-> ["icons"]
               (not= "true" (util/usage "no_simple_icons"))
               (conj "simple_icons")

               (= "true" (util/usage "nosimd"))
               (conj "nosimd"))
        ldflags (cond-> ["-s" "-w"
                         "-X" (str "main.buildHost=" (or (util/env "BUILD_HOST") (util/output-of "uname -n")))
                         "-X" (str "main.release="   (util/release-version))
                         "-X" (str "main.revision="  (util/release-revision))
                         "-X" (str "main.buildTime=" (.truncatedTo (Instant/now) ChronoUnit/SECONDS))]
                  ;; Build type label embedded in the binary, the Dockerfile sets
                  ;; this to "container".
                  (util/env "MONETR_BUILD_TYPE")
                  (conj "-X" (str "main.buildType=" (util/env "MONETR_BUILD_TYPE"))))
        ;; Nothing in monetr needs cgo, without it the binary is static and
        ;; cross compiles without a C toolchain.
        go-env {"CGO_ENABLED" "0" "GOARCH" arch}]
    (println "Building monetr with tags" (str/join "," tags) "for" arch)
    (shell {:extra-env go-env}
           "go build"
           (str "-tags=" (str/join "," tags))
           (str "-ldflags=" (str/join " " ldflags))
           "-o" "build/monetr" "./server/cmd")))

(util/main! build!)
