components {
  id: "cloud"
  component: "/background/cloud.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"cloud\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/main/main.atlas\"\n"
  "}\n"
  ""
  position {
    z: -0.1
  }
  scale {
    x: 0.5
    y: 0.8
  }
}
