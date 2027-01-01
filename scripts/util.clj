(ns util
  "Helpers shared by the scripts that mise runs."
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [clojure.string :as str]))

(defn env [k]
  (not-empty (System/getenv k)))

(defn usage
  "Reads an option from the task's usage spec, mise passes them in as usage_*
  environment variables."
  [k]
  (env (str "usage_" k)))

(defn warn! [message]
  (binding [*out* *err*]
    (println message)))

(defn fail! [message]
  (warn! message)
  (System/exit 1))

(def docker-missing
  "Warning: docker is not installed, the dev and container tasks won't work without it")

(defn docker? []
  (some? (fs/which "docker")))

(defn output-of [& args]
  (->> args
       (apply shell {:out :string})
       :out
       str/trim))

(defn release-version
  "The version embedded in the binary and used to tag the container image, CI
  passes this in for releases and otherwise it comes from git."
  []
  (or (env "RELEASE_VERSION") (output-of "git describe --tag --dirty")))

(defn release-revision []
  (or (env "RELEASE_REVISION") (output-of "git rev-parse HEAD")))

(defn build-host
  "Name of the machine doing the build, Windows has no uname."
  []
  (if (fs/windows?)
    (env "COMPUTERNAME")
    (output-of "uname -n")))

(defn main!
  "Runs f, and when a shell command in it fails exits with that command's exit
  code. The command's own output already says what went wrong, a babashka stack
  trace on top of it is just noise."
  [f]
  (try
    (f)
    (catch clojure.lang.ExceptionInfo e
      (System/exit (or (:exit (ex-data e)) (throw e))))))
