# Сервис поднялся и отвечает
GET {{base}}/api/health
HTTP 200
[Asserts]
jsonpath "$.status" == "ok"
