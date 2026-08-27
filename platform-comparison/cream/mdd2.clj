;; Equivalent minimal full-Clojure implementation for Cream comparison.
(ns mdd2
  (:require [clojure.java.shell :as shell]
            [clojure.string :as str]))

(defn d2-blocks [markdown]
  ;; Clojure's re-seq returns strings/groups, not match positions.
  (map (fn [match] {:line "?" :source (nth match 1)})
       (re-seq #"(?ms)^\s*```d2(?:\s+.*)?\n(.*?)^\s*```\s*$" markdown)))

(defn usage []
  (println "Usage: mdd2 [options] <markdown-file>\n")
  (println "Validate every fenced d2 code block in a Markdown document.\n")
  (println "Arguments:")
  (println "  <markdown-file>  Markdown document whose D2 code fences will be validated.\n")
  (println "Options:")
  (println "  -h, --help  Show this help"))

(defn validate-markdown [file]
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

(defn -main [& args]
  (cond
    (or (empty? args) (= args ["--help"]) (= args ["-h"])) (usage)
    (= 1 (count args)) (validate-markdown (first args))
    :else (do (binding [*out* *err*] (println "Error: expected one Markdown file\n"))
              (usage)
              (System/exit 1))))
