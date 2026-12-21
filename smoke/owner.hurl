# Профиль Владельца
GET {{base}}/api/owner
HTTP 200
[Asserts]
jsonpath "$.name" == "Галкин Алексей"
jsonpath "$.bio" isString
