components {
  id: "spawner"
  component: "/enemy/spawner.script"
}
embedded_components {
  id: "enemy_factory"
  type: "factory"
  data: "prototype: \"/enemy/normal_enemy.go\"\n"
  "dynamic_prototype: true\n"
  ""
}
embedded_components {
  id: "collectionproxy"
  type: "collectionproxy"
  data: "collection: \"/enemy/enemies.collection\"\n"
  ""
}
