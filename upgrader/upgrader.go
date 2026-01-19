components {
  id: "upgrader"
  component: "/upgrader/upgrader.script"
}
embedded_components {
  id: "collectionproxy"
  type: "collectionproxy"
  data: "collection: \"/upgrader/item.collection\"\n"
  ""
}
embedded_components {
  id: "item_factory"
  type: "factory"
  data: "prototype: \"/upgrader/item/speed_boots.go\"\n"
  "dynamic_prototype: true\n"
  ""
}
