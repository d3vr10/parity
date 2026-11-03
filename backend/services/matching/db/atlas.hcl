variable "database_url" {
  type = string
}

env "local" {
  url = var.database_url
  dev = "docker://postgres/16/dev?search_path=public"
  migration {
    dir = "file://migrations"
  }
  lint {
    latest = 1
  }
}
