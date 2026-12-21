# Каталог: три начальных Типа встреч с постоянными Слагами
GET {{base}}/api/meeting-types
HTTP 200
[Asserts]
jsonpath "$.meetingTypes" count == 3
jsonpath "$.meetingTypes[*].slug" contains "znakomstvo"
jsonpath "$.meetingTypes[*].slug" contains "konsultaciya"
jsonpath "$.meetingTypes[*].slug" contains "razbor-proekta"
