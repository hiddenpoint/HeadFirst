package main

func main() {

	/*
		Переменные, функции, структуры: camelCase / PascalCase

			Экспортируемые из пакета вовне (публичные):
			func ParseJSON() {}
			type UserAccount struct {}
			Экспорт не зависит от регистра имени файла!

			Неэкспортируемые (внутренние):
			func parseJSON() {}
			var userName string


		Файлы: lowercase + snake_case

			Правильно: ✅
			user.go
			user_account.go
			http_client.go
			math_utils.go
			lesson_1.go
			http2_client.go
			api_v2.go
			user_v3_test.go

			Неправильно: ❌
			User.go
			userAccount.go
			HTTPClient.go
			lesson1.go      // хуже читается
			http2client.go  // неочевидно


		Пакеты: lowercase

			_ и цифры нежелательны:
			package http2   // допустимо
			package api     // лучше

			Плохо: ❌
			package api_v2
			package lesson_1


		Сокращения.
			Если смысл имени очевиден по контексту, в сообществе Go принято сокращать его:
			использовать i вместо index, max вместо maximum и т. д.
	*/
}
