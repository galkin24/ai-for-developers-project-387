# Тип встречи по Слагу
GET {{base}}/api/meeting-types/znakomstvo
HTTP 200
[Asserts]
jsonpath "$.slug" == "znakomstvo"
jsonpath "$.name" == "Знакомство"
jsonpath "$.durationMinutes" == 15

# Неизвестный Слаг — 404 в формате ошибок API (ADR-0002)
GET {{base}}/api/meeting-types/net-takogo
HTTP 404
[Asserts]
jsonpath "$.code" == "not_found"
jsonpath "$.message" isString
