import "@typespec/http";
import "@typespec/openapi";
import "@typespec/openapi3";

using TypeSpec.Http;
using TypeSpec.OpenAPI;

@service(#{ title: "Calendar API" })
@info(#{ version: "0.1.0" })
@doc("Сервис записи на звонок: типы встреч, свободные слоты и бронирования.")
@server("http://localhost:8080", "Локальный сервер")
namespace Calendar;

@route("/api")
namespace Api {
  @summary("Проверка работоспособности")
  @get
  @route("/health")
  op getHealth(): HealthResponse;

  @summary("Каталог типов встреч")
  @doc("Все типы встреч Владельца: по длительности по возрастанию, при равной длительности — по названию.")
  @get
  @route("/meeting-types")
  op listMeetingTypes(): MeetingTypeList;

  @summary("Тип встречи по Слагу")
  @doc("Тип встречи для страницы /book/{slug}. Неизвестный или сменённый Слаг — 404 `not_found`.")
  @get
  @route("/meeting-types/{slug}")
  op getMeetingType(@path slug: string): MeetingType | NotFoundError;

  @summary("Создание Типа встречи")
  @doc("""
    Владелец создаёт Тип встречи; он сразу появляется в Каталоге.
    Ошибки полей и неизвестные поля в теле — 400 `validation_failed`, Слаг занят — 409 `slug_taken`.
    """)
  @post
  @route("/admin/meeting-types")
  op createMeetingType(@body body: MeetingTypeCreate): CreatedMeetingType | ValidationError | ConflictError;

  @summary("Правка Типа встречи")
  @doc("""
    Владелец меняет у Типа встречи любое подмножество из Слага, названия и описания; длительность не меняется.
    Проверки полей те же, что при создании; свой текущий Слаг ошибкой не считается.
    После смены Слага старая ссылка отдаёт 404 (ADR-0001), Записи хранят Тип встречи таким, каким он был в момент Записи.
    Ошибки полей и неизвестные поля в теле (например, `durationMinutes`) — 400 `validation_failed`,
    неизвестный UUID — 404 `not_found`, Слаг занят другим Типом встречи — 409 `slug_taken`.
    """)
  @patch(#{ implicitOptionality: false })
  @route("/admin/meeting-types/{id}")
  op updateMeetingType(
    @path @format("uuid") id: string,
    @body body: MeetingTypeUpdate,
  ): MeetingType | ValidationError | NotFoundError | ConflictError;

  @summary("Календарь Типа встречи")
  @doc("""
    Слоты Типа встречи на 14 календарных дней с сегодняшнего по Москве. Сетку считает только сервер:
    текущие Рабочие часы Пн–Пт (по умолчанию 09:00–18:00, настраиваются Владельцем), старты с шагом 30 минут,
    Слот целиком в Рабочих часах и начинается строго позже «сейчас».
    Неизвестный Слаг — 404 `not_found`.
    """)
  @get
  @route("/meeting-types/{slug}/slots")
  op getCalendar(@path slug: string): Calendar | NotFoundError;

  @summary("Запись на Слот")
  @doc("""
    Гость записывается на свободный Слот Типа встречи. Проверка Слота и сохранение Записи атомарны:
    из одновременных запросов на пересекающиеся интервалы проходит ровно один.
    Ошибки полей и `start`, который не является Слотом Календаря, — 400 `validation_failed`;
    неизвестный `meetingTypeId` — 404 `not_found`; интервал пересекается с Записью или Личным временем — 409 `slot_taken`.
    """)
  @post
  @route("/bookings")
  op createBooking(@body body: BookingCreate): CreatedBooking | ValidationError | NotFoundError | ConflictError;

  @summary("Предстоящие встречи")
  @doc("""
    Записи Владельца по всем Типам встреч, у которых конец позже «сейчас» (идущая встреча входит),
    по началу по возрастанию, без пагинации. По дням их раскладывает фронт.
    """)
  @get
  @route("/admin/bookings")
  op listUpcomingBookings(): BookingList;

  @summary("Список Личного времени")
  @doc("""
    Всё созданное Владельцем Личное время по началу по возрастанию.
    Личное время — интервал [start, end) внутри Рабочих часов одного рабочего дня по Москве.
    """)
  @get
  @route("/admin/personal-time")
  op listPersonalTime(): PersonalTimeList;

  @summary("Создание Личного времени")
  @doc("""
    Владелец закрывает для записи Гостей интервал [start, end) внутри текущих Рабочих часов одного рабочего дня по Москве:
    оба конца на сетке 30 минут внутри текущих Рабочих часов, минимальная длительность 30 минут,
    дата входит в 14-дневное окно Календаря, начало строго позже «сейчас».
    Моменты приходят в RFC 3339 с любым смещением и нормализуются к Москве.
    Нарушения правил и неизвестные поля в теле — 400 `validation_failed` со всеми нарушениями полей сразу;
    пересечение с Записью или другим Личным временем — 409 `booking_conflict`.
    """)
  @post
  @route("/admin/personal-time")
  op createPersonalTime(@body body: PersonalTimeCreate): CreatedPersonalTime | ValidationError | ConflictError;

  @summary("Удаление Личного времени")
  @doc("""
    Владелец удаляет Личное время по UUID; его Слоты сразу освобождаются, существующие Записи не меняются.
    Неизвестный UUID — 404 `not_found`.
    """)
  @delete
  @route("/admin/personal-time/{id}")
  op deletePersonalTime(@path @format("uuid") id: string): NoContent | NotFoundError;

  @summary("Профиль Владельца")
  @get
  @route("/owner")
  op getOwner(): Owner;

  @summary("Правка профиля Владельца")
  @doc("""
    Владелец меняет любое подмножество полей `name` и `bio`; непереданное поле не меняется.
    `name` обрезается по краям пробелов и после обрезки содержит 1–100 символов Unicode.
    `bio` необязательно, до 500 символов; `bio: ""` очищает описание.
    Неизвестные поля в теле и нарушения правил полей — 400 `validation_failed` со всеми нарушениями сразу.
    """)
  @patch(#{ implicitOptionality: false })
  @route("/admin/owner")
  op updateOwner(@body body: OwnerUpdate): Owner | ValidationError;

  @summary("Рабочие часы")
  @doc("Текущие Рабочие часы Владельца: один непрерывный интервал Пн–Пт по Москве, по умолчанию 09:00–18:00.")
  @get
  @route("/admin/working-hours")
  op getWorkingHours(): WorkingHours;

  @summary("Замена Рабочих часов")
  @doc("""
    Владелец заменяет Рабочие часы одним непрерывным интервалом Пн–Пт по Москве.
    Границы в формате `HH:MM` с ведущими нулями: начало не раньше 07:00, конец не позже 23:00,
    длительность не меньше 4 часов, обе границы на сетке 30 минут, конец строго позже начала.
    Новый график сразу применяется ко всему 14-дневному Календарю, включая сегодня; Сб–Вс остаются выходными.
    Нарушения правил, отсутствующие и неизвестные поля — 400 `validation_failed` со всеми нарушениями сразу.
    Существующие Записи и Личное время не удаляются и не меняются.
    """)
  @put
  @route("/admin/working-hours")
  op updateWorkingHours(@body body: WorkingHours): WorkingHours | ValidationError;
}

@doc("Профиль Владельца, к которому записываются Гости")
model Owner {
  @doc("Имя")
  name: string;

  @doc("Короткое описание; отсутствует, если Владелец его не задал")
  bio?: string;
}

@doc("Правка профиля Владельца: только переданные поля меняются. Других полей в теле быть не должно.")
model OwnerUpdate {
  @doc("Имя: 1–100 символов после обрезки пробелов по краям")
  @maxLength(100)
  name?: string;

  @doc("Короткое описание: до 500 символов; пустая строка очищает описание")
  @maxLength(500)
  bio?: string;
}

@doc("Рабочие часы: один непрерывный интервал рабочих дней Пн–Пт по Москве")
model WorkingHours {
  @doc("Начало рабочего дня, HH:MM по Москве; не раньше 07:00 и на сетке 30 минут")
  @pattern("^([01][0-9]|2[0-3]):[0-5][0-9]$")
  start: string;

  @doc("Конец рабочего дня, HH:MM по Москве; не позже 23:00, на сетке 30 минут, длительность не меньше 4 часов")
  @pattern("^([01][0-9]|2[0-3]):[0-5][0-9]$")
  end: string;
}

@doc("Ответ проверки работоспособности")
model HealthResponse {
  @doc("Состояние сервиса")
  status: "ok";
}

@doc("Тип встречи, которую предлагает Владелец")
model MeetingType {
  @doc("Внутренний идентификатор")
  @format("uuid")
  id: string;

  @doc("Слаг для публичной ссылки /book/{slug}: a-z, 0-9 и одиночные дефисы, уникален среди типов встреч")
  @minLength(3)
  @maxLength(64)
  @pattern("^[a-z0-9]+(-[a-z0-9]+)*$")
  slug: string;

  @doc("Название")
  name: string;

  @doc("Описание")
  description: string;

  @doc("Длительность в минутах")
  @minValue(1)
  durationMinutes: int32;
}

@doc("Длительность Типа встречи в минутах")
union MeetingTypeDuration {
  15,
  30,
  45,
  60,
  90,
  120,
}

@doc("Новый Тип встречи. Других полей в теле быть не должно.")
model MeetingTypeCreate {
  @doc("Слаг по ADR-0001: a-z, 0-9 и одиночные дефисы, 3–64 символа, уникален среди типов встреч")
  @minLength(3)
  @maxLength(64)
  @pattern("^[a-z0-9]+(-[a-z0-9]+)*$")
  slug: string;

  @doc("Название: 1–100 символов после обрезки пробелов по краям")
  @maxLength(100)
  name: string;

  @doc("Описание: 0–500 символов")
  @maxLength(500)
  description: string;

  @doc("Длительность в минутах")
  durationMinutes: MeetingTypeDuration;
}

@doc("Правка Типа встречи: только переданные поля меняются. Других полей в теле быть не должно.")
model MeetingTypeUpdate {
  @doc("Новый Слаг по ADR-0001; старая ссылка после смены отдаёт 404")
  @minLength(3)
  @maxLength(64)
  @pattern("^[a-z0-9]+(-[a-z0-9]+)*$")
  slug?: string;

  @doc("Название: 1–100 символов после обрезки пробелов по краям")
  @maxLength(100)
  name?: string;

  @doc("Описание: 0–500 символов")
  @maxLength(500)
  description?: string;
}

@doc("Тип встречи создан")
model CreatedMeetingType {
  @statusCode statusCode: 201;
  @body body: MeetingType;
}

@doc("Каталог типов встреч")
model MeetingTypeList {
  @doc("Типы встреч по длительности по возрастанию, при равной длительности — по названию")
  meetingTypes: MeetingType[];
}

@doc("Календарь: окно из 14 календарных дней со Слотами одного Типа встречи")
model Calendar {
  @doc("Часовой пояс Владельца, в котором считаются все правила")
  timeZone: "Europe/Moscow";

  @doc("Ровно 14 дней подряд с сегодняшнего по Москве")
  @minItems(14)
  @maxItems(14)
  days: CalendarDay[];
}

@doc("День Календаря")
model CalendarDay {
  @doc("Дата по Москве")
  date: plainDate;

  @doc("Слоты дня по возрастанию начала. У выходных пусто, прошедшие сегодня старты не приходят")
  slots: Slot[];
}

@doc("Слот — интервал сетки Календаря [start, end)")
model Slot {
  @doc("Начало, RFC 3339 со смещением +03:00")
  start: offsetDateTime;

  @doc("Конец, RFC 3339 со смещением +03:00")
  end: offsetDateTime;

  @doc("false — Слот пересекается с Записью или Личным временем (занят)")
  available: boolean;
}

@doc("Запрос Записи")
model BookingCreate {
  @doc("Тип встречи по UUID: смена Слага во время заполнения формы Записи не мешает")
  @format("uuid")
  meetingTypeId: string;

  @doc("Начало Слота из Календаря, RFC 3339 с любым смещением")
  start: offsetDateTime;

  @doc("Имя Гостя: 1–100 символов после обрезки пробелов по краям")
  name: string;

  @doc("Email Гостя: один `@`, точка в домене, не длиннее 254 символов")
  @maxLength(254)
  email: string;

  @doc("Комментарий Гостя, не длиннее 500 символов")
  @maxLength(500)
  comment?: string;
}

@doc("Запись создана")
model CreatedBooking {
  @statusCode statusCode: 201;
  @body body: Booking;
}

@doc("Запись: интервал [start, end), который Гость занял по Типу встречи")
model Booking {
  @doc("Идентификатор Записи")
  @format("uuid")
  id: string;

  @doc("Снимок Типа встречи на момент Записи")
  meetingType: BookingMeetingType;

  @doc("Начало, RFC 3339 со смещением +03:00")
  start: offsetDateTime;

  @doc("Конец, RFC 3339 со смещением +03:00")
  end: offsetDateTime;

  @doc("Гость")
  guest: Guest;

  @doc("Момент создания Записи, RFC 3339 со смещением +03:00")
  createdAt: offsetDateTime;
}

@doc("Предстоящие встречи: Записи с концом позже «сейчас», по началу по возрастанию")
model BookingList {
  @doc("Записи")
  bookings: Booking[];
}

@doc("Тип встречи, каким он был в момент Записи")
model BookingMeetingType {
  @doc("Идентификатор Типа встречи")
  @format("uuid")
  id: string;

  @doc("Название")
  name: string;

  @doc("Описание")
  description: string;

  @doc("Длительность в минутах")
  @minValue(1)
  durationMinutes: int32;
}

@doc("Гость в Записи")
model Guest {
  @doc("Имя")
  name: string;

  @doc("Email")
  email: string;

  @doc("Комментарий; отсутствует, если Гость его не оставил")
  comment?: string;
}

@doc("Личное время: интервал [start, end), который Владелец закрыл для записи Гостей")
model PersonalTime {
  @doc("Внутренний идентификатор Личного времени")
  @format("uuid")
  id: string;

  @doc("Начало, RFC 3339 со смещением +03:00")
  start: offsetDateTime;

  @doc("Конец, RFC 3339 со смещением +03:00")
  end: offsetDateTime;
}

@doc("Новое Личное время. Других полей в теле быть не должно.")
model PersonalTimeCreate {
  @doc("Начало на сетке 30 минут внутри текущих Рабочих часов, RFC 3339 с любым смещением")
  start: offsetDateTime;

  @doc("Конец на сетке 30 минут внутри текущих Рабочих часов, RFC 3339 с любым смещением")
  end: offsetDateTime;
}

@doc("Личное время создано")
model CreatedPersonalTime {
  @statusCode statusCode: 201;
  @body body: PersonalTime;
}

@doc("Список Личного времени по началу по возрастанию")
model PersonalTimeList {
  @doc("Всё созданное Личное время по началу по возрастанию")
  personalTime: PersonalTime[];
}

@doc("Личное время удалено")
model NoContent {
  @statusCode statusCode: 204;
}

@doc("Машинный код ошибки (ADR-0002)")
enum ErrorCode {
  @doc("Нарушены правила полей запроса")
  validation_failed,

  @doc("Ресурс не найден")
  not_found,

  @doc("Интервал пересекается с Записью или Личным временем")
  slot_taken,

  @doc("Интервал пересекается с существующей Записью или другим Личным временем")
  booking_conflict,

  @doc("Слаг занят другим Типом встречи")
  slug_taken,

  @doc("Непредвиденная ошибка сервера")
  internal,
}

@doc("Нарушение правила одного поля запроса")
model FieldError {
  @doc("Имя поля запроса, например `email`")
  field: string;

  @doc("Текст ошибки по-русски")
  message: string;
}

@doc("Ошибка API (ADR-0002)")
model Error {
  @doc("Машинный код ошибки")
  code: ErrorCode;

  @doc("Текст ошибки по-русски")
  message: string;

  @doc("Нарушения по полям; есть только у `validation_failed`")
  fields?: FieldError[];
}

@doc("Ресурс не найден")
@error
model NotFoundError {
  @statusCode statusCode: 404;
  @body body: Error;
}

@doc("Нарушены правила полей запроса или в теле есть неизвестные поля")
@error
model ValidationError {
  @statusCode statusCode: 400;
  @body body: Error;
}

@doc("Конфликт с существующими данными: `slug_taken`, `slot_taken` или `booking_conflict`")
@error
model ConflictError {
  @statusCode statusCode: 409;
  @body body: Error;
}
