;; Validate embedded D2 diagrams in a Markdown document with `d2 --check`.

(ns mdd2
  (:require [clojure.java.shell :as shell]
            [clojure.string :as str]))

(defn d2-blocks
  "Return the D2 fenced code blocks in markdown, with their opening line number."
  [markdown]
  (loop [lines (str/split-lines markdown)
         line-number 1
         blocks []
         block nil]
    (if-let [line (first lines)]
      (cond
        block
        (if (re-matches #"\s*```\s*" line)
          (recur (rest lines) (inc line-number)
                 (conj blocks (assoc block :source (str/join "\n" (:lines block))))
                 nil)
          (recur (rest lines) (inc line-number) blocks
                 (update block :lines conj line)))

        (re-matches #"\s*```d2(?:\s+.*)?" line)
        (recur (rest lines) (inc line-number) blocks
               {:line line-number :lines []})

        :else
        (recur (rest lines) (inc line-number) blocks nil))
      (cond-> blocks block (conj (assoc block :source (str/join "\n" (:lines block))))))))

(defn validate-block
  "Run D2's parser/checker for one block, returning its diagnostic result."
  [{:keys [source] :as block}]
  ;; Jolt's ProcessBuilder requires an explicit working directory.
  (assoc block :result (shell/sh "d2" "--check" "-" :in source :dir ".")))

(defn usage []
  (binding [*out* *err*]
    (println "Usage: mdd2 [MARKDOWN-FILE]")))

(defn -main [& args]
  (let [[file & extra] args]
    (if extra
      (do (usage) (System/exit 2))
      (let [file (or file "example.md")
            blocks (d2-blocks (slurp file))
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
            (System/exit 1)))))))

(apply -main *command-line-args*)
