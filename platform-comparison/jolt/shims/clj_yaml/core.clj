(ns clj-yaml.core)
;; markdown-clj only uses clj-yaml when :parse-meta? is requested. Jolt resolves
;; git/local dependencies, so this keeps markdown-clj's optional Maven require
;; satisfiable; YAML front matter is intentionally unsupported.
(defn parse-string [& _] {})
