document.addEventListener('DOMContentLoaded', () => {
	const generateBtn = document.getElementById('generate-btn')
	const jsonInput = document.getElementById('json-input')
	const goOutput = document.getElementById('go-output')
	const errorMessage = document.getElementById('error-message')

	generateBtn.addEventListener('click', async () => {
		const jsonString = jsonInput.value.trim()

		// Очистка предыдущих результатов
		goOutput.value = ''
		errorMessage.style.display = 'none'
		errorMessage.textContent = ''

		if (!jsonString) {
			errorMessage.textContent = 'Поле JSON не может быть пустым.'
			errorMessage.style.display = 'block'
			return
		}

		try {
			// Отправляем запрос на наш Go-сервер
			const response = await fetch('/generate', {
				method: 'POST',
				headers: {
					'Content-Type': 'application/json',
				},
				body: JSON.stringify({ json_input: jsonString }),
			})

			const data = await response.json()

			if (!response.ok) {
				// Если сервер вернул ошибку (например, 400 Bad Request)
				throw new Error(data.error || 'Произошла неизвестная ошибка')
			}

			// Вставляем результат в поле вывода
			goOutput.value = data.go_struct
		} catch (err) {
			// Показываем ошибку (сетевая или от сервера)
			errorMessage.textContent = err.message
			errorMessage.style.display = 'block'
		}
	})
})
