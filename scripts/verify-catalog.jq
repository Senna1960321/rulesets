# A path to another category can exist and still serve the wrong rules.
def identity: {id, upstream_key, behavior, group};
def target($path; $format): .path == $path and .format == $format;

.schema == 2 and
(.sources == $sources[0]) and
(.rulesets | type == "array" and length > 0) and
(.rulesets | map(identity) | sort_by(.id)) == ($prepared[0] | map(identity) | sort_by(.id)) and
(.rulesets | map(.id) | length == (unique | length)) and
all(.rulesets[];
  .id as $id |
  ($id | test("^[a-z0-9][a-z0-9-]{0,63}$")) and
  (.upstream_key | type == "string" and length > 0) and
  (.behavior == "domain" or .behavior == "ipcidr") and
  (.group | type == "string" and length > 0) and
  (.clients |
    keys == ["clash", "loon", "quantumultx", "shadowrocket", "singbox", "surge"] and
    (.clash | target("mihomo/" + $id + ".yaml"; "yaml")) and
    (.singbox | target("singbox/" + $id + ".srs"; "srs")) and
    .quantumultx.requires_force_policy == true and
    (. as $clients | all("surge", "loon", "shadowrocket", "quantumultx";
      . as $name | $clients[$name] | target($name + "/" + $id + ".list"; "text")
    ))
  )
)
