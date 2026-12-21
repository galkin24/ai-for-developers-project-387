# Фронтенд: Go отдаёт собранное SPA на / (ADR-0004)
GET {{base}}/
HTTP 200
[Asserts]
header "Content-Type" contains "text/html"
body contains "<div id=\"app\"></div>"
xpath "string(//title)" == "Календарь звонков"

# Фолбэк SPA: прямая ссылка Гостя на Календарь Типа встречи
GET {{base}}/book/konsultaciya
HTTP 200
[Asserts]
header "Content-Type" contains "text/html"
body contains "<div id=\"app\"></div>"

# Фолбэк SPA: раздел Владельца
GET {{base}}/admin
HTTP 200
[Asserts]
header "Content-Type" contains "text/html"
body contains "<div id=\"app\"></div>"

# Неизвестный путь API не перехватывается фолбэком: 404 в формате ADR-0002
GET {{base}}/api/nope
HTTP 404
[Asserts]
header "Content-Type" contains "application/json"
jsonpath "$.code" == "not_found"
