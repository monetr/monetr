(ns container
  "Builds, pushes, signs and verifies monetr's container image."
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [cheshire.core :as json]
   [clojure.string :as str]))

;; Everything here is configured through environment variables so the same
;; settings reach the tasks that container:sign and container:verify depend on:
;;
;; CONTAINER_REGISTRY    Registries to tag and push to, separated by commas.
;;                       Defaults to ghcr.io, docker.io and quay.io.
;; CONTAINER_PLATFORMS   Platforms to build, defaults to linux/amd64,linux/arm64.
;; CONTAINER_TAG_LATEST  Set to false to skip the latest tag.
;; RELEASE_VERSION       Version to build and tag, defaults to git describe.
;; RELEASE_REVISION      Revision to build, defaults to the current commit.
;; SIGN_RECURSIVE        Set to true to sign every platform image of a multi
;;                       platform build.
;; SIGN_TLOG_UPLOAD      Set to false to keep signatures out of the public
;;                       Sigstore Rekor transparency log.

(def build-metadata-file "build/docker-build-manifest.json")
(def push-metadata-file  "build/docker-container-push-manifest.json")
(def digest-file         "build/docker-container-push.digest")
(def signing-config-file "build/cosign-signing-config-no-tlog.json")

(def annotations
  [["org.opencontainers.image.url"         "https://monetr.app"]
   ["org.opencontainers.image.source"      "https://github.com/monetr/monetr"]
   ["org.opencontainers.image.authors"     "elliot.courant@monetr.app"]
   ["org.opencontainers.image.vendor"      "monetr"]
   ["org.opencontainers.image.licenses"    "FSL-1.1-MIT"]
   ["org.opencontainers.image.description" "monetr's budgeting application"]])

(defn env [k]
  (not-empty (System/getenv k)))

(defn output-of [& args]
  (->> args
       (apply shell {:out :string})
       :out
       str/trim))

(defn registries []
  (if-let [registry (env "CONTAINER_REGISTRY")]
    (str/split registry #"\s*,\s*")
    ["ghcr.io/monetr/monetr"
     "docker.io/monetr/monetr"
     "quay.io/monetr/monetr"]))

(defn release-version []
  (or (env "RELEASE_VERSION") (output-of "git describe --tag --dirty")))

(defn build!
  "Builds the image for every platform with buildx, and pushes it to every
  registry when push? is true."
  [push?]
  (let [release (release-version)
        revision (or (env "RELEASE_REVISION") (output-of "git rev-parse HEAD"))
        ;; Container tags don't have the leading v.
        tags (cond-> [(str/replace release #"^v" "")]
               (not= "false" (env "CONTAINER_TAG_LATEST")) (conj "latest"))
        metadata (conj annotations ["org.opencontainers.image.version" release]
                       ["org.opencontainers.image.revision" revision])]
    (fs/create-dirs "build")
    (apply shell
           (concat ["docker" "buildx" "build"]
                   (when push? ["--push"])
                   ["-f" "Dockerfile"
                    "--platform"      (or (env "CONTAINER_PLATFORMS") "linux/amd64,linux/arm64")
                    "--build-arg"     "GOFLAGS=-tags=icons,simple_icons"
                    "--build-arg"     (str "RELEASE=" release)
                    "--build-arg"     (str "REVISION=" revision)
                    "--build-arg"     (str "BUILD_HOST=" (output-of "uname -n"))
                    "--metadata-file" (if push? push-metadata-file build-metadata-file)]
                   (mapcat (fn [[k v]] ["--label" (str "index:" k "=" v)]) metadata)
                   (mapcat (fn [[k v]] ["--annotation" (str "index:" k "=" v)]) metadata)
                   (for [registry (registries)
                         tag tags
                         arg ["-t" (str registry ":" tag)]]
                     arg)
                   ["."]))))

(defn pushed-digest []
  (get (json/parse-string (slurp push-metadata-file)) "containerimage.digest"))

(defn tlog-upload? []
  (not= "false" (env "SIGN_TLOG_UPLOAD")))

(defn sign! []
  (let [digest (pushed-digest)]
    ;; Later steps can read the digest from this file, or in GitHub Actions as
    ;; steps.<id>.outputs.digest.
    (spit digest-file digest)
    (when-let [output (env "GITHUB_OUTPUT")]
      (spit output (str "digest=" digest "\n") :append true))
    ;; cosign v3 turns --use-signing-config on by default, and that mode rejects
    ;; --tlog-upload=false. To keep PR builds out of the public Rekor
    ;; transparency log cosign gets a signing config built from the default
    ;; Sigstore services with the Rekor and timestamp authority entries
    ;; stripped, matching what --tlog-upload=false used to do.
    (when-not (tlog-upload?)
      (shell "cosign signing-config create --with-default-services --no-default-rekor --no-default-tsa --out"
             signing-config-file))
    (doseq [registry (registries)]
      (println "cosign sign" (str registry "@" digest))
      (apply shell
             (concat ["cosign" "sign" "--yes"]
                     (when (= "true" (env "SIGN_RECURSIVE")) ["--recursive"])
                     (when-not (tlog-upload?) ["--signing-config" signing-config-file])
                     [(str registry "@" digest)])))))

(defn verify! []
  (let [digest (pushed-digest)]
    (doseq [registry (registries)]
      (println "cosign verify" (str registry "@" digest))
      (apply shell
             (concat ["cosign" "verify"
                      "--certificate-identity-regexp" (or (env "SIGN_CERT_IDENTITY_REGEX") "^https://github.com/monetr/monetr/")
                      "--certificate-oidc-issuer"     (or (env "SIGN_OIDC_ISSUER") "https://token.actions.githubusercontent.com")]
                     (when-not (tlog-upload?) ["--insecure-ignore-tlog"])
                     [(str registry "@" digest)])))))

(try
  (case (first *command-line-args*)
    "build"  (build! false)
    "push"   (build! true)
    "sign"   (sign!)
    "verify" (verify!))
  (catch clojure.lang.ExceptionInfo e
    (System/exit (or (:exit (ex-data e)) (throw e)))))
