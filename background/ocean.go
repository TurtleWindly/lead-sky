components {
  id: "ocean"
  component: "/background/ocean.script"
}
embedded_components {
  id: "sprite"
  type: "sprite"
  data: "default_animation: \"ocean_bg\"\n"
  "material: \"/builtins/materials/sprite.material\"\n"
  "textures {\n"
  "  sampler: \"texture_sampler\"\n"
  "  texture: \"/main/main.atlas\"\n"
  "}\n"
  ""
  position {
    z: -0.2
  }
  scale {
    x: 0.8
  }
}
