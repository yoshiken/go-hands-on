data "external_schema" "ent" {
  program = [
    "go",
    "run",
    "-mod=mod",
    "entgo.io/ent/cmd/ent",
    "describe",
    "./ent/schema"
  ]
}

env "local" {
  src = data.external_schema.ent.url
  dev = "docker://mysql/8/dev"
  url = "mysql://root:password@localhost:3306/go_hands_on"
  migration {
    dir = "file://migrations"
  }
}

env "docker" {
  src = data.external_schema.ent.url
  dev = "docker://mysql/8/dev"
  url = "mysql://root:password@go-hands-on-mysql:3306/go_hands_on"
  migration {
    dir = "file://migrations"
  }
}