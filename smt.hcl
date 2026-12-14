# Configuration for maintaining the repository source layout.

ignore = ["_*", ".*", "vendor", "testdata", "tmp", "lab"]

general {
  recursive    = true
  verbose      = false
  sort_specs   = true
  strip_header = false
  merge_groups = false
}

comments {
  strip_todo    = false
  strip_markers = false
}

imports {
  group_imports  = true
  local_prefixes = ["github.com/olekukonko/tablewriter/"]
  clean_aliases  = true
}

struct {
  sort_fields = false
}

func {
  sort_args = false
}
