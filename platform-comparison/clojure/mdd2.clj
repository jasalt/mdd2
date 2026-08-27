#!/usr/bin/env bb
;; Equivalent short-lived CLI implementation for Babashka/JVM Clojure comparison.

(ns mdd2
  (:require [babashka.cli :as cli]
            [clojure.java.shell :as shell]
            [clojure.string :as str]))

(defn d2-blocks [markdown]
  ;; Clojure's re-seq returns strings/groups, not match positions.
  (map (fn [match] {:line "?" :source (nth match 1)})
       (re-seq #"(?ms)^\s*```d2(?:\s+.*)?\n(.*?)^\s*```\s*$" markdown)))

(defn validate-markdown [{:keys [file]}]
  (let [blocks (d2-blocks (slurp file))
        failures (filter #(not (zero? (get-in % [:result :exit])))
                         (map #(assoc % :result (shell/sh "d2" "--check" "-" :in (:source %) :dir ".")) blocks))]
    (if (empty? failures)
      (println "Validated" (count blocks) "D2 code block(s) in" file)
      (do
        (binding [*out* *err*]
          (doseq [{:keys [line result]} failures]
            (println (str file ":" line ": D2 validation failed"))
            (print (:err result))))
        (System/exit 1)))))

(def config
  {:exec-fn validate-markdown
   :spec {:file {:positional true :require true :ref "<markdown-file>"
                 :desc "Markdown document whose D2 code fences will be validated."}}
   :args->opts [:file]
   :restrict-args true
   :doc "Validate every fenced d2 code block in a Markdown document."})

(defn -main [& args]
  (cli/dispatch config (if (seq args) args ["--help"]) {:prog "mdd2" :help true}))

(apply -main *command-line-args*)
