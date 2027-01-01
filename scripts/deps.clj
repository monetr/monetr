(ns deps
  "Installs the node modules."
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [util]))

(defn install! []
  (shell "pnpm install --frozen-lockfile --ignore-scripts")
  ;; pnpm leaves this alone when there is nothing to install, touching it keeps
  ;; the install from running again on every task that depends on it.
  (fs/set-last-modified-time "node_modules/.modules.yaml" (System/currentTimeMillis)))

(util/main! install!)
