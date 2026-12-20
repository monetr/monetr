(ns simple-icons
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]))

;; renovate: datasource=git-refs depName=simple-icons packageName=https://github.com/simple-icons/simple-icons.git
(def simple-icons-version "14.15.0")

(def sources-dir "server/icons/sources/simple-icons")

(fs/delete-tree sources-dir)
(shell "git -c advice.detachedHead=false clone --quiet --depth 1 --branch" simple-icons-version
       "https://github.com/simple-icons/simple-icons.git" sources-dir)
