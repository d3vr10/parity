variable "TAG" {
  default = "dev"
}

group "default" {
  targets = [
    "matching",
    "identity",
    "profiles",
    "chat",
    "calls",
    "moderation",
    "presence",
    "gateway",
    "bff",
    "parityctl",
    "web",
  ]
}

target "go-base" {
  context    = "../../backend"
  dockerfile = "docker/go-service.Dockerfile"
}

target "matching" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./services/matching/cmd/matching"
    BINARY      = "matching"
  }
  tags = ["parity-matching:${TAG}"]
}

target "identity" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./services/identity/cmd/identity"
    BINARY      = "identity"
  }
  tags = ["parity-identity:${TAG}"]
}

target "profiles" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./services/profiles/cmd/profiles"
    BINARY      = "profiles"
  }
  tags = ["parity-profiles:${TAG}"]
}

target "chat" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./services/chat/cmd/chat"
    BINARY      = "chat"
  }
  tags = ["parity-chat:${TAG}"]
}

target "calls" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./services/calls/cmd/calls"
    BINARY      = "calls"
  }
  tags = ["parity-calls:${TAG}"]
}

target "moderation" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./services/moderation/cmd/moderation"
    BINARY      = "moderation"
  }
  tags = ["parity-moderation:${TAG}"]
}

target "presence" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./services/presence/cmd/presence"
    BINARY      = "presence"
  }
  tags = ["parity-presence:${TAG}"]
}

target "gateway" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./services/gateway/cmd/gateway"
    BINARY      = "gateway"
  }
  tags = ["parity-gateway:${TAG}"]
}

target "bff" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./services/bff/cmd/bff"
    BINARY      = "bff"
  }
  tags = ["parity-bff:${TAG}"]
}

target "parityctl" {
  inherits = ["go-base"]
  args = {
    SERVICE_PKG = "./cmd/parityctl"
    BINARY      = "parityctl"
  }
  tags = ["parityctl:${TAG}"]
}

target "web" {
  context    = "../../frontend"
  dockerfile = "Dockerfile"
  tags       = ["parity-web:${TAG}"]
}
