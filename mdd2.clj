#!/usr/bin/env jolt
;; Validate embedded D2 diagrams in a Markdown document with `d2 --check`.

(ns mdd2
  (:require [babashka.cli :as cli]
            [clojure.java.shell :as shell]
            [clojure.string :as str]
            [markdown.core :as markdown]))

(def fence-pattern #"(?s)<pre><code class=\"d2\">(.*?)</code></pre>")
(def html-escapes {"&gt;" ">" "&lt;" "<" "&amp;" "&" "&quot;" "\"" "&#39;" "'"})

(defn unescape-html [text]
  (str/replace text #"&gt;|&lt;|&amp;|&quot;|&#39;"
               (fn [escape] (get html-escapes escape escape))))

(defn d2-fence-lines [markdown-text]
  (keep-indexed (fn [index line]
                  (when (re-matches #"\s*```d2(?:\s+.*)?" line)
                    (inc index)))
                (str/split-lines markdown-text)))

(defn d2-blocks
  "Render Markdown through markdown-clj, then select rendered D2 code fences."
  [markdown-text]
  (let [html (markdown/md-to-html-string markdown-text)
        sources (map (comp unescape-html second) (re-seq fence-pattern html))]
    (map (fn [line source] {:line line :source source})
         (d2-fence-lines markdown-text)
         sources)))

(defn validate-block [{:keys [source] :as block}]
  ;; Jolt's ProcessBuilder requires an explicit working directory.
  (assoc block :result (shell/sh "d2" "--check" "-" :in source :dir ".")))

(defn validate-markdown [{:keys [file]}]
  (let [blocks (d2-blocks (slurp file))
        results (map validate-block blocks)
        failures (filter #(not (zero? (get-in % [:result :exit]))) results)]
    (if (empty? failures)
      (println "Validated" (count blocks) "D2 code block(s) in" file)
      (do
        (binding [*out* *err*]
          (doseq [{:keys [line result]} failures]
            (println (str file ":" line ": D2 validation failed"))
            (print (:err result))
            (when-not (str/ends-with? (:err result) "\n") (println))))
        (System/exit 1)))))

(def cli-spec
  {:file {:positional true
          :require true
          :ref "<markdown-file>"
          :desc "Markdown document whose D2 code fences will be validated."}})

(def cli-config
  {:exec-fn validate-markdown
   :spec cli-spec
   :args->opts [:file]
   :restrict-args true
   :doc "Validate every fenced d2 code block in a Markdown document."})

(defn -main [& args]
  (if (empty? args)
    (cli/dispatch cli-config ["--help"] {:prog "mdd2" :help true})
    (cli/dispatch cli-config args {:prog "mdd2" :help true})))
