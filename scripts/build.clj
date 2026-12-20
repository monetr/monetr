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
      host-arch (output-of "uname -m")
      ;; Building arm64 on an amd64 linux host (like the container build does)
      ;; needs the cross compiling gcc. There isn't anything setup for cross
      ;; compiling on macOS yet.
      cross-arm64? (and (= "arm64" arch)
                        (= "Linux" (output-of "uname -s"))
                        (not (#{"aarch64" "arm64"} host-arch)))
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
      go-env (cond-> {"CGO_ENABLED" "1" "GOARCH" arch}
               cross-arm64? (assoc "CC" "aarch64-linux-gnu-gcc"))]
  (println "Building monetr with tags" (str/join "," tags) "for" arch)
  (shell {:extra-env go-env}
         "go build"
         (str "-tags=" (str/join "," tags))
         (str "-ldflags=" (str/join " " ldflags))
         "-o" "build/monetr" "./server/cmd"))
