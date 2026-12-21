# Краткая выжимка отчёта Lighthouse для агента: оценки категорий и
# проваленные проверки (score < 0.9) с несколькими примерами элементов.
. as $r
| {
    lighthouseVersion: .lighthouseVersion,
    url: (.finalDisplayedUrl // .requestedUrl),
    fetchTime: .fetchTime,
    training: (.training // null),
    categories: (.categories | map_values(.score)),
    findings: [
      .categories | to_entries[] | .key as $cat | .value.auditRefs[]
      | select(.weight > 0 or .group == "metrics")
      | $r.audits[.id] as $a
      | select($a != null and $a.score != null and $a.score < 0.9
               and ($a.scoreDisplayMode | IN("binary", "numeric", "metricSavings")))
      | {
          key: ("lighthouse:" + $a.id),
          category: $cat,
          id: $a.id,
          title: $a.title,
          score: $a.score,
          displayValue: ($a.displayValue // null),
          examples: [
            ($a.details.items // [])[:3][]
            | (.node.snippet // .node.selector // .url // .source.url // null)
            | select(. != null) | tostring | .[:200]
          ]
        }
    ] | unique_by(.key) | sort_by(.score)
  }
