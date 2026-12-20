(ns images
  (:require
   [babashka.fs :as fs]
   [babashka.process :refer [shell]]
   [util]))

(def output-dir "build/images/output")

(defn generate! []
  (when-not (fs/which "convert")
    (util/fail! "ImageMagick is not installed, unable to regenerate image assets"))
  (fs/create-dirs output-dir)
  (let [icons (mapv (fn [size]
                      (let [dimensions (str size "x" size)
                            icon (str output-dir "/favicon-" dimensions ".png")]
                        (shell "convert" "images/logo.png" "-gravity" "center" "-resize" dimensions
                               "-background" "transparent" "-extent" dimensions icon)
                        icon))
                    [16 24 32 64])
        favicon (str output-dir "/favicon.ico")]
    (apply shell "convert" (conj icons favicon))
    (println "Generated" favicon)))

(util/main! generate!)
