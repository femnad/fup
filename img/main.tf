terraform {
  required_providers {
    docker = {
      source  = "kreuzwerker/docker"
      version = "4.7.0"
    }
  }
}

provider "docker" {
  registry_auth {
    address     = "registry-1.docker.io"
    config_file = "~/.docker/config.json"
  }
}
