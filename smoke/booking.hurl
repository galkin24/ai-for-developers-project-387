# Запись Гостя: первый свободный Слот Консультации из Календаря, затем тот же Слот ещё раз — 409.
# Файлы идут параллельно в одном контейнере; другие сценарии Записей не создают.
GET {{base}}/api/meeting-types/konsultaciya
HTTP 200
[Captures]
meeting_type_id: jsonpath "$.id"

GET {{base}}/api/meeting-types/konsultaciya/slots
HTTP 200
[Captures]
start: jsonpath "$.days[*].slots[?(@.available == true)].start" nth 0

POST {{base}}/api/bookings
{
  "meetingTypeId": "{{meeting_type_id}}",
  "start": "{{start}}",
  "name": "Smoke Гость",
  "email": "smoke@example.com"
}
HTTP 201
[Asserts]
jsonpath "$.id" isString
jsonpath "$.meetingType.name" == "Консультация"
jsonpath "$.start" == "{{start}}"
jsonpath "$.guest.email" == "smoke@example.com"

POST {{base}}/api/bookings
{
  "meetingTypeId": "{{meeting_type_id}}",
  "start": "{{start}}",
  "name": "Smoke Гость",
  "email": "smoke@example.com"
}
HTTP 409
[Asserts]
jsonpath "$.code" == "slot_taken"
