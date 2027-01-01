(ns dev
  "Runs monetr's local development environment with docker compose."
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [clojure.string :as str]
   [util])
  (:import
   [java.security SecureRandom]
   [java.util UUID]))

(def source-dir           (str (fs/cwd)))
(def build-dir            (str source-dir "/build"))
(def output-dir           (str build-dir "/development"))
(def development-env-file (str (fs/home) "/.monetr/development.env"))

(defn read-env-file
  "Reads the KEY=value lines of an env file, the same file compose is given
  with --env-file."
  [path]
  (when (fs/exists? path)
    (->> (str/split-lines (slurp path))
         (map str/trim)
         (remove #(or (str/blank? %) (str/starts-with? % "#")))
         (keep #(re-matches #"([A-Za-z_][A-Za-z0-9_]*)=(.*)" %))
         (into {} (map (fn [[_ k v]] [k v]))))))

;; Every setting the development environment reads. Each one comes from your
;; shell first, then ~/.monetr/development.env, then the default here.
(def defaults
  {"MONETR_LOCAL_DOMAIN"               "monetr.local"
   "MONETR_EMAIL_VERIFICATION_ENABLED" "true"
   "MONETR_STRIPE_TAXES_ENABLED"       "true"
   "MONETR_KMS_PROVIDER"               "openbao"
   "MONETR_STORAGE_PROVIDER"           "s3"
   "DISABLE_GO_RELOAD"                 "false"
   "MONETR_SENTRY_DSN"                 nil
   "NGROK_AUTH"                        nil
   "NGROK_HOSTNAME"                    nil
   "NGROK_ENABLED"                     nil})

(def settings
  (let [from-file (read-env-file development-env-file)]
    (into {}
          (map (fn [[k default]] [k (or (util/env k) (get from-file k) default)]))
          defaults)))

(def local-domain (get settings "MONETR_LOCAL_DOMAIN"))
(def certificate-dir (str build-dir "/certificates/" local-domain))
(def token-alphabet "abcdefghijklmnopqrstuvwxyz1234567890")

(defn random-string [length alphabet]
  (let [random (SecureRandom.)]
    (apply str (repeatedly length #(nth alphabet (.nextInt random (count alphabet)))))))

(defn persisted!
  "Reads a generated value from a file in the development directory, generating
  and writing it the first time. Keeping these stable means data encrypted
  with a dev key or token stays readable between runs."
  [file generate]
  (let [path (str output-dir "/" file)]
    (when-not (fs/exists? path)
      (fs/create-dirs (fs/parent path))
      (spit path (generate)))
    (str/trim (slurp path))))

(defn fill
  "Fills in the @NAME@ placeholders in a template, anything without a value is
  left empty."
  [template vars]
  (str/replace template #"@([A-Za-z0-9_]+)@" #(str (get vars (second %)))))

(defn render! [template output vars]
  (fs/create-dirs (fs/parent output))
  (spit output (fill (slurp template) vars)))

(defn read-kms-provider []
  (let [provider (or (not-empty (get settings "MONETR_KMS_PROVIDER")) "plaintext")]
    (when-not (#{"aws" "vault" "openbao" "plaintext"} provider)
      (util/fail! (str "Invalid KMS provider MONETR_KMS_PROVIDER=" provider
                       ", valid options are: aws, vault, openbao, plaintext")))
    provider))

(defn configure!
  "Writes out the compose files and the haproxy config for the current
  settings. Returns the docker compose arguments to use, without docker itself,
  and the domains that need to be in /etc/hosts."
  []
  (let [kms-provider (read-kms-provider)
        storage-provider (get settings "MONETR_STORAGE_PROVIDER")
        ngrok? (or (get settings "NGROK_AUTH") (= "true" (get settings "NGROK_ENABLED")))
        vault-token (when (#{"vault" "openbao"} kms-provider)
                      (persisted! (str kms-provider "/token.txt")
                                  #(str "dev-" (random-string 24 token-alphabet))))
        [kms-key-id kms-backing-key] (when (= "aws" kms-provider)
                                       (str/split-lines
                                        (persisted! "kms/key.txt"
                                                    #(str (UUID/randomUUID) "\n" (random-string 64 "0123456789abcdef")))))
        ;; Each optional service has a compose file, a haproxy backend and a
        ;; subdomain. The ones marked :optional are listed in the banner once
        ;; everything is up, along with whatever you need to log into them.
        services (cond-> [{:compose "docker-compose.monetr.yaml.in" :haproxy "mail" :domain "my"}
                          {:domain "mail"}]
                   ngrok?
                   (conj {:compose  "docker-compose-ngrok.monetr.yaml.in"
                          :haproxy  "ngrok"
                          :domain   "ngrok"
                          :optional true
                          :about    (some->> (get settings "NGROK_HOSTNAME") (str "External: https://"))})

                   (= "aws" kms-provider)
                   (conj {:compose "docker-compose.aws-kms.yaml.in"})

                   (#{"vault" "openbao"} kms-provider)
                   (conj {:compose  (str "docker-compose." kms-provider "-kms.yaml.in")
                          :haproxy  kms-provider
                          :domain   kms-provider
                          :optional true
                          :about    (str "Token: " vault-token)})

                   (= "s3" storage-provider)
                   (conj {:compose  "docker-compose.s3-storage.yaml.in"
                          :haproxy  "s3"
                          :domain   "s3"
                          :optional true
                          :about    "User: monetr Pass: password"}))
        vars (merge settings
                    {"SOURCE_DIR"                 source-dir
                     "BUILD_DIR"                  build-dir
                     "LOCAL_PROTOCOL"             "https"
                     "HAPROXY_CONFIG_FILE"        (str output-dir "/haproxy/haproxy.cfg")
                     "LOCAL_CERTIFICATE_DIR"      certificate-dir
                     "VALKEY_CONFIG_FILE"         (str output-dir "/valkey.conf")
                     "VALKEY_PASSWORD"            (persisted! "valkey-password.txt"
                                                              #(random-string 24 token-alphabet))
                     "MONETR_KMS_PROVIDER"        kms-provider
                     "MONETR_STORAGE_ENABLED"     (str (contains? #{"s3" "filesystem"} storage-provider))
                     "VAULT_ROOT_TOKEN"           vault-token
                     "AWS_KMS_KEY_ID"             kms-key-id
                     "AWS_KMS_BACKING_KEY"        kms-backing-key
                     "AWS_KMS_SEED_FILE"          (str output-dir "/kms/seed.yaml")})
        ;; The haproxy config pulls in the backend of every service that's
        ;; enabled.
        vars (into vars
                   (for [{:keys [haproxy]} services
                         :when haproxy]
                     [(str (str/upper-case haproxy) "_HAPROXY_CONFIG")
                      (fill (slurp (str "compose/" haproxy ".haproxy.cfg.in")) vars)]))
        compose-files (for [{:keys [compose]} services
                            :when compose]
                        (let [output (str output-dir "/" (str/replace compose #"\.in$" ""))]
                          (render! (str "compose/" compose) output vars)
                          output))]
    (when (= "filesystem" storage-provider)
      (fs/create-dirs (str output-dir "/storage")))
    (when (= "aws" kms-provider)
      (render! "compose/kms.yaml.in" (get vars "AWS_KMS_SEED_FILE") vars))
    (when (#{"vault" "openbao"} kms-provider)
      (render! (str "compose/" kms-provider "-config.toml.in") (str output-dir "/" kms-provider "/config.toml") vars))
    (render! "compose/valkey.conf.in" (get vars "VALKEY_CONFIG_FILE") vars)
    (render! "compose/haproxy.cfg.in" (get vars "HAPROXY_CONFIG_FILE") vars)
    {:vars     vars
     :services services
     :domains  (for [{:keys [domain]} services :when domain] (str domain "." local-domain))
     :compose  (concat ["compose" "--project-directory" source-dir]
                      (mapcat #(vector "-f" %) compose-files)
                      (when (fs/exists? development-env-file)
                        ["--env-file" development-env-file]))}))

;; The containers run as you so anything they write into the repo, like the
;; encryption key, is yours. Bash doesn't export UID and doesn't set GID at all,
;; so compose would otherwise fall back to running monetr as root. Windows has no
;; id, and Docker Desktop doesn't map users onto the repo the same way anyway.
(defn host-user []
  (when-not (fs/windows?)
    {"UID" (util/output-of "id -u")
     "GID" (util/output-of "id -g")}))

(defn compose! [{:keys [compose vars]} & args]
  (apply shell {:extra-env (merge (host-user)
                                  {"LOCAL_PROTOCOL"      (get vars "LOCAL_PROTOCOL")
                                   "MONETR_LOCAL_DOMAIN" local-domain})}
         "docker" (concat compose args)))

(defn certificates!
  "The local TLS certificate is required for OAuth2, mkcert also installs its CA
  which may prompt for a password."
  []
  (let [key-file (str certificate-dir "/key.pem")
        cert-file (str certificate-dir "/cert.pem")]
    (when-not (and (fs/exists? key-file) (fs/exists? cert-file))
      (println (str "Setting up local development TLS certificate (*." local-domain "), you may be prompted for a password"))
      (fs/create-dirs certificate-dir)
      (shell "mkcert -install")
      (shell "mkcert -key-file" key-file "-cert-file" cert-file (str "*." local-domain)))))

(defn hosts-file! [domains]
  (println (str "Setting up " (str/join ", " domains) " in your /etc/hosts file, you may be prompted for a password"))
  ;; sudo won't find hostess on its own since it comes from mise.
  (apply shell "sudo" (str (fs/which "hostess")) "add" (concat domains ["127.0.0.1"])))

(defn up! []
  (let [{:keys [vars domains services] :as config} (configure!)
        protocol (get vars "LOCAL_PROTOCOL")
        optional (filter :optional services)]
    (certificates!)
    (hosts-file! domains)
    (compose! config "up" "--detach" "--wait" "--remove-orphans" "--build")
    (println
     (str/join
      "\n"
      (concat
       ["-- ========================================================================="
        "--"
        "-- monetr is now running locally."
        (str "-- You can access monetr via " protocol "://my." local-domain)
        (str "-- Emails sent during development can be seen at " protocol "://mail." local-domain)
        "-- PostgreSQL can be accessed from your host via: psql -h localhost -p 15432 -U postgres"
        "--"]
       (when (seq optional)
         (concat
          ["-- Optional Services:"]
          (for [{:keys [domain about]} optional]
            (str "--  " protocol "://" domain "." local-domain (some->> about (str " "))))
          ["--"]))
       ["-- More information here: https://monetr.app/documentation/development/local_development/"
        "--"
        "-- When you are done you can shutdown the local development environment using:"
        "--   mise run dev:down"
        "--"
        "-- ========================================================================="])))))

(defn down! []
  (if-not (zero? (:exit (shell {:out :string :err :string :continue true} "docker info")))
    (println "Docker is not running, nothing to shut down")
    (let [config (configure!)
          quiet-compose (fn [& args]
                          (apply shell {:continue true}
                                 "docker" "--log-level" "ERROR" (concat (:compose config) args)))]
      ;; Clean up the Plaid links and Stripe customers that were created
      ;; locally before the data is gone.
      (quiet-compose "exec" "monetr" "/tmp/monetr" "-c" "/build/compose/monetr.yaml" "development" "clean:plaid")
      (quiet-compose "exec" "monetr" "/tmp/monetr" "-c" "/build/compose/monetr.yaml" "development" "clean:stripe")
      (quiet-compose "down" "--remove-orphans" "-v")
      (fs/delete-tree output-dir))))

(util/main!
 #(let [command (first *command-line-args*)]
    (when-not (util/docker?)
      (util/warn! util/docker-missing)
      ;; clean depends on dev:down, without docker there is nothing to shut down
      ;; so that shouldn't stop it.
      (System/exit (if (= "down" command) 0 1)))
    (case command
      "up" (up!)
      "down" (down!)
      "logs" (apply compose! (configure!) "logs" (remove nil? [(when-not (= "true" (util/usage "no_follow")) "-f")
                                                               (util/usage "container")]))
      "restart" (apply compose! (configure!) "restart" (remove nil? [(util/usage "container")]))
      "shell" (compose! (configure!) "exec" (util/usage "container") "/bin/sh")
      "sql" (compose! (configure!) "exec" "postgres" "psql" "-U" "postgres")
      "valkey" (let [config (configure!)]
                 (compose! config "exec" "valkey" "valkey-cli" "--no-auth-warning"
                           "--user" "monetr" "--pass" (get-in config [:vars "VALKEY_PASSWORD"]))))))
